package eu.eutampieri.kubedt.sources.httppolling

import eu.eutampieri.kubedt.common.MqttEventBus
import eu.eutampieri.kubedt.common.getBroker
import eu.eutampieri.kubedt.common.getTopic
import eu.eutampieri.kubedt.common.getSourceConfig
import eu.eutampieri.kubedt.common.proto.event
import eu.eutampieri.kubedt.common.with
import eu.eutampieri.kubedt.sources.common.buildEvent
import eu.eutampieri.kubedt.sources.common.createParser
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
    val values = parser(body)
    if (values.isEmpty()) {
        error("None of ${config.propertiesList.map { it.name }} could be parsed from the response of $url")
    }
    val (brokerHost, brokerPort) = getBroker()
    val eventBus = MqttEventBus(brokerHost, brokerPort.toUInt())
    // Publish every parsed property: with JSON_OBJECT one response can carry several.
    // Wait for the broker's acknowledgements before disconnecting, or the process can exit
    // before the values are sent. A failed publish throws, so the Job is retried.
    values.map { (property, value) ->
        val ev = buildEvent(value)
        val e2eEvent = ev.with { event { endToEndId = ev.id } }
        eventBus.publish("${getTopic()}/$property", e2eEvent.toByteArray())
    }.forEach { it.await() }
    eventBus.disconnect().await()
}
