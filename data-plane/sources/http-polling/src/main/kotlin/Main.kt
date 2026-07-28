package eu.eutampieri.dsddt.sources.httppolling

import eu.eutampieri.dsddt.ast.proto.Type
import eu.eutampieri.dsddt.common.MqttEventBus
import eu.eutampieri.dsddt.common.proto.ParsingStrategy
import eu.eutampieri.dsddt.common.proto.SourceConfigurationKt.property
import eu.eutampieri.dsddt.common.proto.event
import eu.eutampieri.dsddt.common.proto.sourceConfiguration
import eu.eutampieri.dsddt.common.with
import eu.eutampieri.dsddt.sources.common.buildEvent
import eu.eutampieri.dsddt.sources.common.createParser
import io.ktor.client.*
import io.ktor.client.call.*
import io.ktor.client.engine.cio.*
import io.ktor.client.request.*
import kotlinx.coroutines.flow.map

suspend fun main() {
    /*val config = getSourceConfig()
    assert(config.hasParsingStrategy() && config.hasHost())*/
    val config = sourceConfiguration {
        parsingStrategy = ParsingStrategy.SINGLE_VALUE
        host = "http://nodered.apps.eutampieri.eu/sample-data"
        properties.add(property {
            name = "data"
            type = Type.INT
        })
    }

    val url = config.host

    val parser = createParser(config.parsingStrategy, config.propertiesList)
    val client = HttpClient(CIO)
    val response = client.get(url)
    val body = response.body<String>()
    val value = parser(body)[0]
    val event = buildEvent(value.second)
    val e2eEvent = event.with { event { endToEndId = event.id} }
    val eventBus = MqttEventBus("192.168.1.9", 1883u)
    eventBus.publish("dsddt/"+value.first, e2eEvent.toByteArray())
    eventBus.disconnect()
}