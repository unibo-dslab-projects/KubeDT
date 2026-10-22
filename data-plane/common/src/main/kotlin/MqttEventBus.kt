package eu.eutampieri.dsddt.common

import com.hivemq.client.mqtt.MqttClient
import com.hivemq.client.mqtt.datatypes.MqttQos
import com.hivemq.client.mqtt.lifecycle.MqttDisconnectSource
import com.hivemq.client.mqtt.mqtt5.message.publish.Mqtt5Publish
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import java.util.UUID
import java.util.concurrent.CompletableFuture
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.min

private const val SESSION_EXPIRY_SECONDS = 300L
private const val RECONNECT_INITIAL_DELAY_MS = 1_000L
private const val RECONNECT_MAX_DELAY_MS = 30_000L
// Unacknowledged QoS 1 messages the broker may send this client before waiting for acknowledgements.
private const val INBOUND_WINDOW = 1024

class MqttEventBus(
    host: String,
    port: UInt,
    username: String? = null,
    password: String? = null,
    tls: Boolean = false,
) {
    private val client = run {
        // Reconnect only once a connection has succeeded: if the broker is down at startup,
        // connect() throws and the process exits, so Kubernetes restarts it.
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
                    val delay = min(RECONNECT_INITIAL_DELAY_MS shl min(reconnector.attempts, 5), RECONNECT_MAX_DELAY_MS)
                    reconnector.reconnect(true).delay(delay, TimeUnit.MILLISECONDS)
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
        connect.send()
        blockingClient.toAsync()
    }

	fun listen(topic: String, handler: (message: ByteArray) -> Unit ) {
        client.subscribeWith()
            .topicFilter(topic)
            .qos(MqttQos.AT_LEAST_ONCE)
            .callback{
                handler(it.payloadAsBytes)
            }
            .send()
    }

	/**
	 * Publishes at QoS 1. The returned future completes once the broker acknowledges the message,
	 * and completes exceptionally (after logging) if it is rejected or cannot be sent.
	 */
	fun publish(topic: String, message: ByteArray): CompletableFuture<Unit> {
        return client.publishWith()
            .topic(topic)
            .qos(MqttQos.AT_LEAST_ONCE)
            .payload(message)
            .send()
            .thenApply { result -> result.error.ifPresent { throw it } }
            .whenComplete { _, error ->
                if (error != null) {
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
        client.subscribeWith()
            .topicFilter(topic)
            .qos(MqttQos.AT_LEAST_ONCE)
            .callback { channel.trySend(it) }
            .manualAcknowledgement(true)
            .send()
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
