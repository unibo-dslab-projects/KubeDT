package eu.eutampieri.dsddt.common

import com.hivemq.client.mqtt.MqttClient
import com.hivemq.client.mqtt.datatypes.MqttQos
import com.hivemq.client.mqtt.lifecycle.MqttDisconnectSource
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.runBlocking
import java.util.UUID
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.min

private const val SESSION_EXPIRY_SECONDS = 300L
private const val RECONNECT_INITIAL_DELAY_MS = 1_000L
private const val RECONNECT_MAX_DELAY_MS = 30_000L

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

	fun publish(topic: String, message: ByteArray) {
        client.publishWith().topic(topic).payload(message).send()
	}

    fun events(topic: String): Flow<ByteArray> {
        val channel = Channel<ByteArray>(Channel.BUFFERED)
        this.listen(topic) { payload ->
            channel.trySend(payload)
        }
        return channel.receiveAsFlow()
    }
    fun disconnect() {
        client.disconnect()
    }
}
