package eu.eutampieri.kubedt.common

import kotlin.test.assertEquals
import kotlin.test.Test
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue

class ValueParserTest {
    @Test
    fun `stringToLong ValueParser returns a Value with the parsed value`() {
        val value: Value<Long>? = ValueParsers.stringToLong("42")
        assertNotNull(value)
        assertEquals(42, value.value)
    }

    @Test
    fun `stringToLong ValueParser returns null when passed garbage`() {
        val value: Value<Long>? = ValueParsers.stringToLong("garbage")
        assertNull(value)
    }

    @Test
    fun `stringToDouble ValueParser returns a Value with the parsed value`() {
        val value: Value<Double>? = ValueParsers.stringToDouble("3.14")
        assertNotNull(value)
        assertEquals(3.14, value.value)
    }

    @Test
    fun `stringToDouble ValueParser returns null when passed garbage`() {
        val value: Value<Double>? = ValueParsers.stringToDouble("garbage")
        assertNull(value)
    }

    @Test
    fun `stringToBoolean ValueParser returns a Value with the parsed value`() {
        val value: Value<Boolean>? = ValueParsers.stringToBoolean("false")
        assertNotNull(value)
        assertEquals(false, value.value)
    }

    @Test
    fun `stringToBoolean ValueParser returns null when passed garbage`() {
        val value: Value<Boolean>? = ValueParsers.stringToBoolean("garbage")
        assertNull(value)
    }

    @Test
    fun `toPublishable returns an empty list if the underlying value is null`() {
        val value = ValueParsers.stringToBoolean("")
        val publishable = ValueParsers.toPublishable("", value)
        assert(publishable.isEmpty())
    }

    @Test
    fun `toPublishable returns a list with a single pair of topic and value`() {
        val value = ValueParsers.stringToBoolean("true")
        val publishable = ValueParsers.toPublishable("topic", value)
        assertNotNull(value) // Otherwise the assertion below won't compile
        assertEquals(listOf(Pair("topic", value)), publishable)
    }
    @Test
    fun `json deserialization extracts requested key from an object - integers`() {
        val json = "{\"value\": 123}"
        val keys = listOf(Pair("value", ValueType.Int))
        val expected = listOf(Pair("value", LongValue(123)))
        val parsed = ValueParsers.json(keys)(json)
        assertEquals(expected, parsed)
    }

    @Test
    fun `json deserialization extracts requested key from an object - doubles`() {
        val json = "{\"value\": 123.456}"
        val keys = listOf(Pair("value", ValueType.Double))
        val expected = listOf(Pair("value", DoubleValue(123.456)))
        val parsed = ValueParsers.json(keys)(json)
        assertEquals(expected, parsed)
    }

    @Test
    fun `json deserialization extracts requested key from an object - int to double`() {
        val json = "{\"value\": 123}"
        val keys = listOf(Pair("value", ValueType.Double))
        val expected = listOf(Pair("value", DoubleValue(123.0)))
        val parsed = ValueParsers.json(keys)(json)
        assertEquals(expected, parsed)
    }

    @Test
    fun `json deserialization extracts requested key from an object - booleans`() {
        val json = "{\"value\": true}"
        val keys = listOf(Pair("value", ValueType.Boolean))
        val expected = listOf(Pair("value", BooleanValue(true)))
        val parsed = ValueParsers.json(keys)(json)
        assertEquals(expected, parsed)
    }

    @Test
    fun `json deserialization returns an empty list if value don't match their stated type`() {
        val json = "{\"notADouble\": true, \"notALong\": 123.456, \"notABoolean\": 123}"
        val keys = listOf(
            Pair("notADouble", ValueType.Double),
            Pair("notALong", ValueType.Int),
            Pair("notABoolean", ValueType.Boolean)
        )
        val parsed = ValueParsers.json(keys)(json)
        assertTrue( parsed.isEmpty())
    }

    @Test
    fun `json deserialization extracts requested key from an object - strings`() {
        val json = "{\"value\": \"true\"}"
        val keys = listOf(Pair("value", ValueType.String))
        val expected = listOf(Pair("value", StringValue("true")))
        val parsed = ValueParsers.json(keys)(json)
        assertEquals(expected, parsed)
    }

    @Test
    fun `json deserialization returns an empty list for malformed JSON`() {
        val keys = listOf(Pair("value", ValueType.Int))
        assertTrue(ValueParsers.json(keys)("{\"value\": ").isEmpty())
    }

    @Test
    fun `json deserialization returns an empty list for a non-object body`() {
        val keys = listOf(Pair("value", ValueType.Int))
        assertTrue(ValueParsers.json(keys)("42").isEmpty())
    }

    @Test
    fun `fromString ValueParser returns a Value with the parsed value`() {
        val value: Value<String>? = ValueParsers.fromString("test")
        assertNotNull(value)
        assertEquals("test", value.value)
    }

    @Test
    fun `numeric and boolean ValueParsers ignore surrounding whitespace`() {
        assertEquals(42L, ValueParsers.stringToLong("42\n")?.value)
        assertEquals(3.14, ValueParsers.stringToDouble(" 3.14\r\n")?.value)
        assertEquals(true, ValueParsers.stringToBoolean("true\n")?.value)
    }

    @Test
    fun `fromString ValueParser keeps whitespace`() {
        assertEquals(" on\n", ValueParsers.fromString(" on\n")?.value)
    }
}
