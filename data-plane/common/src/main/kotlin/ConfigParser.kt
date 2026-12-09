package eu.eutampieri.kubedt.common

import eu.eutampieri.kubedt.ast.proto.Context
import eu.eutampieri.kubedt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.kubedt.common.proto.SourceConfiguration
import java.net.URI
import kotlin.io.encoding.Base64

private const val CONFIG_ENV_VAR: String = "KUBEDT_CONFIG"
private const val TOPIC_ENV_VAR: String = "KUBEDT_TOPIC"
private const val BROKER_ENV_VAR: String = "KUBEDT_BROKER"

private fun getConfig(): ByteArray {
    val data = System.getenv(CONFIG_ENV_VAR)
    // The control plane encodes with Go's base64.URLEncoding.
    return Base64.UrlSafe.decode(data)
}

fun getTopic(): String {
    return System.getenv(TOPIC_ENV_VAR)
}

fun getBroker(): Pair<String, Int> {
    val raw = System.getenv(BROKER_ENV_VAR)
        ?: error("$BROKER_ENV_VAR environment variable is not set")
    val colon = raw.lastIndexOf(':')
    return if (colon > 0) {
        raw.substring(0, colon) to raw.substring(colon + 1).toInt()
    } else {
        raw to 1883
    }
}

data class MqttEndpoint(val host: String, val port: Int, val tls: Boolean)

/**
 * Parses a broker address as given in a Source's `host` field.
 * Accepts `mqtt://host[:port]`, `mqtts://host[:port]` and a bare `host[:port]`.
 */
fun parseMqttEndpoint(raw: String): MqttEndpoint {
    val uri = URI(if ("://" in raw) raw else "mqtt://$raw")
    val tls = when (uri.scheme.lowercase()) {
        "mqtt", "tcp" -> false
        "mqtts", "ssl", "tls" -> true
        else -> error("Unsupported MQTT scheme '${uri.scheme}' in '$raw'")
    }
    val host = uri.host?.removeSurrounding("[", "]")
        ?: error("No host in MQTT address '$raw'")
    val port = if (uri.port != -1) uri.port else if (tls) 8883 else 1883
    return MqttEndpoint(host, port, tls)
}

fun getSourceConfig(): SourceConfiguration {
    return SourceConfiguration
        .newBuilder()
        .mergeFrom(getConfig())
        .build()
}

fun getDigitalTwinConfig(): DigitalTwinConfiguration {
    return DigitalTwinConfiguration
        .newBuilder()
        .mergeFrom(getConfig())
        .build()
}

fun getEvaluatorConfig(): Context {
    return Context
        .newBuilder()
        .mergeFrom(getConfig())
        .build()
}
