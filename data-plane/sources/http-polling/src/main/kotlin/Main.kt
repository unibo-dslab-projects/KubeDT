package eu.eutampieri.dsddt.sources.httppolling

import eu.eutampieri.dsddt.common.MqttEventBus
import eu.eutampieri.dsddt.common.getBroker
import eu.eutampieri.dsddt.common.getTopic
import eu.eutampieri.dsddt.common.getSourceConfig
import eu.eutampieri.dsddt.common.proto.event
import eu.eutampieri.dsddt.common.with
import eu.eutampieri.dsddt.sources.common.buildEvent
import eu.eutampieri.dsddt.sources.common.createParser
import io.ktor.client.*
import io.ktor.client.call.*
import io.ktor.client.engine.cio.*
import io.ktor.client.request.*
import kotlinx.coroutines.future.await

suspend fun main() {
    val config = getSourceConfig()
    assert(config.hasParsingStrategy() && config.hasHost())

    val url = config.host
    val parser = createParser(config.parsingStrategy, config.propertiesList)
    val client = HttpClient(CIO)
    val response = client.get(url)
    val body = response.body<String>()
    val value = parser(body)[0]
    val ev = buildEvent(value.second)
    val e2eEvent = ev.with { event { endToEndId = ev.id } }
    val (brokerHost, brokerPort) = getBroker()
    val eventBus = MqttEventBus(brokerHost, brokerPort.toUInt())
    // Wait for the broker's acknowledgement before disconnecting, or the process can exit
    // before the value is sent. A failed publish throws, so the Job is retried.
    eventBus.publish("${getTopic()}/${value.first}", e2eEvent.toByteArray()).await()
    eventBus.disconnect().await()
}
