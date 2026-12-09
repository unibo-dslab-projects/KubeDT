package eu.eutampieri.kubedt.common
import com.google.protobuf.kotlin.isNotEmpty
import eu.eutampieri.kubedt.common.proto.Event
import eu.eutampieri.kubedt.common.proto.event
import kotlin.test.Test
import kotlin.test.assertContentEquals
import kotlin.test.assertEquals
import kotlin.test.assertNotEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull

class EventBuilderTest {
    @Test
    fun `emptyEvent creates an event with all fields unset`() {
        val event: Event = EventBuilder.emptyEvent()
        assertFalse(event.hasBooleanValue() || event.hasIntValue() || event.hasDoubleValue())
        assertEquals(0, event.id.size())
        assertEquals(0,event.producer.size())
        assertEquals(0L,event.timestamp)
    }

    @Test
    fun `randomId returns an event with the id field set to 16 bytes`() {
        val event = EventBuilder.randomId()
        assertEquals(16, event.id.size())
    }

    @Test
    fun `randomId returns a different value every time`() {
        val first = EventBuilder.randomId()
        val second = EventBuilder.randomId()
        assertNotEquals(first.id, second.id)
    }

    @Test
    fun `producer() returns an event with the producer field set`() {
        val id = "56e3a1aa-f6fe-426b-b701-942389691cbb"
        val parsedId = Utils.parseUUID(id)
        val withProducer = EventBuilder.producer(id)
        val event = withProducer()
        assertContentEquals(parsedId, event.producer.toByteArray())
    }

    @Test
    fun `with() updates the event`() {
        val event = EventBuilder.emptyEvent().with(EventBuilder.randomId)
        assertNotEquals(0, event.id.size())
    }

    @Test
    fun `with() does not overwrite previously set fields`() {
        val event = EventBuilder.emptyEvent()
            .with(EventBuilder.randomId)
            .with(EventBuilder.producer("68006c3e-f3b4-4d3f-bf26-af0f2963ac93"))
        assertNotEquals(0, event.id.size())
    }

    @Test
    fun `currentTimestamp() returns an event with the timestamp field set`() {
        val event = EventBuilder.currentTimestamp()
        assertNotEquals(0L, event.timestamp)
    }

    @Test
    fun `currentTimestamp() returns an increasing value`() {
        val first = EventBuilder.currentTimestamp()
        Thread.sleep(10)
        val second = EventBuilder.currentTimestamp()
        assert(first.timestamp < second.timestamp)
    }

    @Test
    fun `value() returns an event with the given value - Long`() {
        val value = 123L
        val event = EventBuilder.value(LongValue(value))()
        assertEquals(value, event.intValue)
    }

    @Test
    fun `value() returns an event with the given value - Double`() {
        val value = 123.123
        val event = EventBuilder.value(DoubleValue(value))()
        assertEquals(value, event.doubleValue)
    }

    @Test
    fun `value() returns an event with the given value - Boolean`() {
        val value = true
        val event = EventBuilder.value(BooleanValue(value))()
        assertEquals(value, event.booleanValue)
    }

    @Test
    fun `value() returns an event with the given value - String`() {
        val value = "example"
        val event = EventBuilder.value(StringValue(value))()
        assertEquals(value, event.stringValue)
    }

    @Test
    fun `with() keeps a String value`() {
        val event = EventBuilder.emptyEvent()
            .with(EventBuilder.randomId)
            .with(EventBuilder.value(StringValue("example")))
            .with(EventBuilder.currentTimestamp)
        assert(event.hasStringValue())
        assertEquals("example", event.stringValue)
    }

    @Test
    fun `can set the end-to-end id`() {
        val old = EventBuilder.emptyEvent().with { EventBuilder.randomId() }
        val new = EventBuilder.emptyEvent().with { event{ endToEndId = old.id } }
        assert(new.endToEndId.isNotEmpty())
    }
}