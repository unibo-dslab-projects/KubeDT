package eu.eutampieri.kubedt.common

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class ConfigParserTest {
    @Test
    fun `parseMqttEndpoint parses an mqtt URL with a port`() {
        val endpoint = parseMqttEndpoint("mqtt://example.com:1884")
        assertEquals(MqttEndpoint("example.com", 1884, false), endpoint)
    }

    @Test
    fun `parseMqttEndpoint defaults to port 1883 for mqtt`() {
        val endpoint = parseMqttEndpoint("mqtt://example.com")
        assertEquals(MqttEndpoint("example.com", 1883, false), endpoint)
    }

    @Test
    fun `parseMqttEndpoint enables TLS and defaults to port 8883 for mqtts`() {
        val endpoint = parseMqttEndpoint("mqtts://example.com")
        assertEquals(MqttEndpoint("example.com", 8883, true), endpoint)
    }

    @Test
    fun `parseMqttEndpoint accepts a bare host`() {
        val endpoint = parseMqttEndpoint("example.com")
        assertEquals(MqttEndpoint("example.com", 1883, false), endpoint)
    }

    @Test
    fun `parseMqttEndpoint accepts a bare host with a port`() {
        val endpoint = parseMqttEndpoint("example.com:1884")
        assertEquals(MqttEndpoint("example.com", 1884, false), endpoint)
    }

    @Test
    fun `parseMqttEndpoint strips the brackets from an IPv6 address`() {
        val endpoint = parseMqttEndpoint("mqtt://[::1]:1883")
        assertEquals(MqttEndpoint("::1", 1883, false), endpoint)
    }

    @Test
    fun `parseMqttEndpoint rejects an unsupported scheme`() {
        assertFailsWith<IllegalStateException> { parseMqttEndpoint("http://example.com") }
    }
}
