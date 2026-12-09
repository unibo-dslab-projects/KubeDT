package eu.eutampieri.kubedt.common

import kotlinx.coroutines.flow.take
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.runBlocking
import java.util.concurrent.CompletableFuture
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.random.Random
import kotlin.test.assertContentEquals
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds


class MqttEventBusTest {
    private val bus = MqttEventBus("broker.emqx.io", 1883u)
    private val defaultWaitingTime = 2.seconds

    private fun listen(topic: String, wait: Duration): CompletableFuture<List<ByteArray>> {
        val result = CompletableFuture<List<ByteArray>>()
        var data = listOf<ByteArray>()
        this.bus.listen(topic) {
            // Listen and append
            data = data + it
        }
        Thread {
            Thread.sleep(wait.inWholeMilliseconds)
            result.complete(data)
        }.start()
        return result
    }

    private fun randomTopic(): String = "test-${Random.nextInt()}"

    @Test
    fun `listening to an event bus should return no events`() {
        val events = this.listen(this.randomTopic(), defaultWaitingTime).get()
        assertEquals(0, events.size)
    }

    @Test
    fun `publishing to an event bus should return it when listening`() {
        val topic = this.randomTopic()
        val testMessage = "TestMessage".toByteArray()
        val subscription = this.listen(topic, defaultWaitingTime)
        this.bus.publish(topic, testMessage)
        val events = subscription.get()
        assertEquals(1, events.size)
        assertContentEquals(testMessage, events[0])
    }

    @Test
    fun `publishing to an event bus should return it when listening - sequence`() {
        val topic = this.randomTopic()
        val testMessage = "TestMessage".toByteArray()
        val subscription = this.bus.events(topic)
        this.bus.publish(topic, testMessage)
        val events = runBlocking {
            subscription.take(1).toList()
        }
        assertEquals(1, events.size)
        assertContentEquals(testMessage, events[0])
    }
}