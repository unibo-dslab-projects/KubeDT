package eu.eutampieri.dsddt.common

import com.hivemq.client.mqtt.MqttClient
import com.hivemq.client.mqtt.datatypes.MqttQos
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.runBlocking
import java.util.UUID

class MqttEventBus(
    host: String,
    port: UInt,
    username: String? = null,
    password: String? = null,
    tls: Boolean = false,
) {
    private val client = run {
        val builder = MqttClient.builder()
            .identifier(UUID.randomUUID().toString())
            .serverHost(host)
            .serverPort(port.toInt())
            .useMqttVersion5()
        if (tls) {
            builder.sslWithDefaultConfig()
        }
        val blockingClient = builder.buildBlocking()
        val connect = blockingClient.connectWith()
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
