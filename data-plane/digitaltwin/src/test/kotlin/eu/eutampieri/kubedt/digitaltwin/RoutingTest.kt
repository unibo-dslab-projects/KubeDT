package eu.eutampieri.kubedt.digitaltwin

import eu.eutampieri.kubedt.common.DoubleValue
import eu.eutampieri.kubedt.common.EventBuilder
import eu.eutampieri.kubedt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.kubedt.common.proto.Event
import io.ktor.client.plugins.websocket.WebSockets as ClientWebSockets
import io.ktor.client.plugins.websocket.webSocket
import io.ktor.server.testing.testApplication
import io.ktor.websocket.Frame
import io.ktor.websocket.readText
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.withTimeout
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.time.Duration.Companion.milliseconds

class RoutingTest {
    @Test
    fun `events are sent to WebSocket clients as JSON`() = testApplication {
        val property = DigitalTwinConfiguration.Property.newBuilder()
            .setName("temperature")
            .setTopic("ns/uid/temperature")
            .build()
        val event = EventBuilder.value(DoubleValue(21.5))()
        val events = MutableSharedFlow<Pair<DigitalTwinConfiguration.Property, Event>>(replay = 1)
        events.emit(property to event)
        EventsSingleton.set(events)

        application { module() }
        val client = createClient { install(ClientWebSockets) }

        client.webSocket("/events") {
            val frame = withTimeout(5_000.milliseconds) { incoming.receive() }
            assertIs<Frame.Text>(frame)
            assertEquals("""{"property":"temperature","value":21.5}""", frame.readText())
        }
    }
}
