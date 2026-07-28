package eu.eutampieri.dsddt.common

import eu.eutampieri.dsddt.ast.proto.Context
import eu.eutampieri.dsddt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.dsddt.common.proto.SourceConfiguration
import kotlin.io.encoding.Base64

private const val CONFIG_ENV_VAR: String = "DSDDT_CONFIG"
private const val TOPIC_ENV_VAR: String = "DSDDT_TOPIC"

private fun getConfig(): ByteArray {
    val data = System.getenv(CONFIG_ENV_VAR)
    return Base64.decode(data)
}

fun getTopic(): String {
    return System.getenv(TOPIC_ENV_VAR)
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