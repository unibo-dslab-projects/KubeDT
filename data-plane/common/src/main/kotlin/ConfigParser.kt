package eu.eutampieri.dsddt.common

import eu.eutampieri.dsddt.ast.proto.Context
import eu.eutampieri.dsddt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.dsddt.common.proto.SourceConfiguration
import kotlin.io.encoding.Base64

private const val CONFIG_ENV_VAR: String = "DSDDT_CONFIG"
private const val TOPIC_ENV_VAR: String = "DSDDT_TOPIC"
private const val BROKER_ENV_VAR: String = "DSDDT_BROKER"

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
