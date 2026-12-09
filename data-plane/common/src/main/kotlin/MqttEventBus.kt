package eu.eutampieri.kubedt.common

import com.hivemq.client.mqtt.MqttClient
import com.hivemq.client.mqtt.datatypes.MqttQos
import com.hivemq.client.mqtt.lifecycle.MqttDisconnectSource
import com.hivemq.client.mqtt.mqtt5.exceptions.Mqtt5PubAckException
import com.hivemq.client.mqtt.mqtt5.exceptions.Mqtt5SubAckException
import com.hivemq.client.mqtt.mqtt5.message.publish.Mqtt5Publish
import com.hivemq.client.mqtt.mqtt5.message.publish.puback.Mqtt5PubAckReasonCode
import com.hivemq.client.mqtt.mqtt5.message.subscribe.suback.Mqtt5SubAck
import com.hivemq.client.mqtt.mqtt5.message.subscribe.suback.Mqtt5SubAckReasonCode
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import java.util.UUID
import java.util.concurrent.CompletableFuture
import java.util.concurrent.CompletionException
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.min
import kotlin.system.exitProcess

private const val SESSION_EXPIRY_SECONDS = 300L
private const val RECONNECT_INITIAL_DELAY_MS = 1_000L
private const val RECONNECT_MAX_DELAY_MS = 30_000L
// Unacknowledged QoS 1 messages the broker may send this client before waiting for acknowledgements.
private const val INBOUND_WINDOW = 1024

/** Delay before the attempt following [attempts] failed ones: 1 s doubling up to 30 s. */
internal fun backoffMs(attempts: Int): Long =
    min(RECONNECT_INITIAL_DELAY_MS shl min(attempts, 5), RECONNECT_MAX_DELAY_MS)

/**
 * Whether the broker refused a SUBSCRIBE or PUBLISH as not authorized. VerneMQ accepts connections
 * before its auth plugins are loaded and refuses everything meanwhile, so this is retried.
 */
internal fun isNotAuthorized(error: Throwable): Boolean =
    when (val cause = if (error is CompletionException) error.cause else error) {
        is Mqtt5SubAckException -> Mqtt5SubAckReasonCode.NOT_AUTHORIZED in cause.mqttMessage.reasonCodes
        is Mqtt5PubAckException -> cause.mqttMessage.reasonCode == Mqtt5PubAckReasonCode.NOT_AUTHORIZED
        else -> false
    }

/** The broker kept refusing a SUBSCRIBE or PUBLISH until the retry delay reached its maximum. */
internal class RetriesExhausted(what: String, cause: Throwable) :
    RuntimeException("Broker kept refusing $what (${(cause.cause ?: cause).message})", cause)

/**
 * Runs [send] again, after [delayMs], for as long as it fails with an error [shouldRetry] accepts.
 * Once the next delay would reach [maxDelayMs] it fails with [RetriesExhausted] instead. Any other
 * outcome completes the returned future.
 */
internal fun <T> retrying(
    what: String,
    shouldRetry: (Throwable) -> Boolean = ::isNotAuthorized,
    delayMs: (Int) -> Long = ::backoffMs,
    maxDelayMs: Long = RECONNECT_MAX_DELAY_MS,
    attempts: Int = 0,
    send: () -> CompletableFuture<T>,
): CompletableFuture<T> =
    send().handle { value, error ->
        val delay = delayMs(attempts)
        when {
            error == null -> CompletableFuture.completedFuture(value)
            !shouldRetry(error) -> CompletableFuture.failedFuture(error)
            delay >= maxDelayMs -> CompletableFuture.failedFuture(RetriesExhausted(what, error))
            else -> {
                System.err.println("Broker refused $what (${(error.cause ?: error).message}); retrying in ${delay}ms")
                CompletableFuture.runAsync({}, CompletableFuture.delayedExecutor(delay, TimeUnit.MILLISECONDS))
                    .thenCompose { retrying(what, shouldRetry, delayMs, maxDelayMs, attempts + 1, send) }
            }
        }
    }.thenCompose { it }

/**
 * Exits when the broker kept refusing: the subscription or the message would be lost for good,
 * so the process dies and Kubernetes (or compose) restarts it, as when the first connect fails.
 */
private fun exitIfExhausted(error: Throwable) {
    val cause = if (error is CompletionException) error.cause else error
    if (cause is RetriesExhausted) {
        System.err.println("${cause.message}; exiting")
        exitProcess(1)
    }
}

class MqttEventBus(
    host: String,
    port: UInt,
    username: String? = null,
    password: String? = null,
    tls: Boolean = false,
) {
    private val client = run {
        // Reconnect only once a connection has succeeded: if the broker is down at startup,
        // the process exits, so Kubernetes (or compose) restarts it.
        val connectedOnce = AtomicBoolean(false)
        val builder = MqttClient.builder()
            .identifier(UUID.randomUUID().toString())
            .serverHost(host)
            .serverPort(port.toInt())
            .useMqttVersion5()
            .addConnectedListener {
                connectedOnce.set(true)
                System.err.println("Connected to MQTT broker $host:$port")
            }
            .addDisconnectedListener { context ->
                System.err.println("Disconnected from MQTT broker $host:$port (${context.source}): ${context.cause.message}")
                if (connectedOnce.get() && context.source != MqttDisconnectSource.USER) {
                    // Subscriptions are restored after reconnecting, even if the broker dropped the session.
                    val reconnector = context.reconnector
                    reconnector.reconnect(true).delay(backoffMs(reconnector.attempts), TimeUnit.MILLISECONDS)
                }
            }
        if (tls) {
            builder.sslWithDefaultConfig()
        }
        val blockingClient = builder.buildBlocking()
        val connect = blockingClient.connectWith()
            // Keep the session across short outages, so the broker queues QoS 1 messages meanwhile.
            .cleanStart(false)
            .sessionExpiryInterval(SESSION_EXPIRY_SECONDS)
        connect.restrictions().receiveMaximum(INBOUND_WINDOW).applyRestrictions()
        if (!username.isNullOrEmpty()) {
            val auth = connect.simpleAuth().username(username)
            if (!password.isNullOrEmpty()) {
                auth.password(password.toByteArray(Charsets.UTF_8))
            }
            auth.applySimpleAuth()
        }
        try {
            connect.send()
        } catch (e: Exception) {
            // Exit explicitly: throwing only ends the calling thread, and the threads of a bus
            // connected earlier would keep a half-connected process running forever.
            System.err.println("Cannot connect to MQTT broker $host:$port: ${e.message}; exiting")
            exitProcess(1)
        }
        blockingClient.toAsync()
    }

	fun listen(topic: String, handler: (message: ByteArray) -> Unit ) {
        subscribe(topic) {
            client.subscribeWith()
                .topicFilter(topic)
                .qos(MqttQos.AT_LEAST_ONCE)
                .callback{
                    handler(it.payloadAsBytes)
                }
                .send()
        }
    }

    /**
     * Sends a SUBSCRIBE until the broker grants it: a refused one is otherwise silent, and the
     * subscriber would never receive anything. The process exits if the broker keeps refusing it.
     */
    private fun subscribe(topic: String, send: () -> CompletableFuture<Mqtt5SubAck>) {
        retrying("SUBSCRIBE to $topic", send = send).whenComplete { _, error ->
            if (error != null) {
                exitIfExhausted(error)
                System.err.println("Failed to subscribe to $topic: ${(error.cause ?: error).message}")
            }
        }
    }

	/**
	 * Publishes at QoS 1. The returned future completes once the broker acknowledges the message,
	 * and completes exceptionally (after logging) if it is rejected or cannot be sent. A message
	 * refused as not authorized is sent again with a backoff; the process exits if the broker
	 * keeps refusing it.
	 */
	fun publish(topic: String, message: ByteArray): CompletableFuture<Unit> {
        return retrying("PUBLISH to $topic") {
            client.publishWith()
                .topic(topic)
                .qos(MqttQos.AT_LEAST_ONCE)
                .payload(message)
                .send()
        }
            .thenApply { result -> result.error.ifPresent { throw it } }
            .whenComplete { _, error ->
                if (error != null) {
                    exitIfExhausted(error)
                    System.err.println("Failed to publish to $topic: ${(error.cause ?: error).message}")
                }
            }
	}

    /**
     * Messages on [topic], without loss: each one is acknowledged only after the collector has
     * taken it, so the broker never has more than [INBOUND_WINDOW] QoS 1 messages in flight to
     * this client and queues the rest. The channel is unbounded so it never rejects a message;
     * only QoS 0 messages, which the broker sends regardless, can make it grow past the window.
     */
    fun events(topic: String): Flow<ByteArray> {
        val channel = Channel<Mqtt5Publish>(Channel.UNLIMITED)
        subscribe(topic) {
            client.subscribeWith()
                .topicFilter(topic)
                .qos(MqttQos.AT_LEAST_ONCE)
                .callback { channel.trySend(it) }
                .manualAcknowledgement(true)
                .send()
        }
        return flow {
            for (publish in channel) {
                emit(publish.payloadAsBytes)
                publish.acknowledge()
            }
        }
    }
    /** The returned future completes once the DISCONNECT has been sent. */
    fun disconnect(): CompletableFuture<Unit> {
        return client.disconnect().thenApply { }
    }
}
