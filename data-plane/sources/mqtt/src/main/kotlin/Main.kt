package eu.eutampieri.kubedt.sources.mqtt

import eu.eutampieri.kubedt.common.MqttEventBus
import eu.eutampieri.kubedt.common.getBroker
import eu.eutampieri.kubedt.common.getTopic
import eu.eutampieri.kubedt.common.getSourceConfig
import eu.eutampieri.kubedt.common.parseMqttEndpoint
import eu.eutampieri.kubedt.common.proto.event
import eu.eutampieri.kubedt.common.with
import eu.eutampieri.kubedt.sources.common.buildEvent
import eu.eutampieri.kubedt.sources.common.createParser
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.asFlow
import kotlinx.coroutines.flow.flatMapConcat
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.runBlocking

@OptIn(ExperimentalCoroutinesApi::class)
fun main() = runBlocking {
    val config = getSourceConfig()
    assert(config.hasParsingStrategy() && config.hasHost())

    val parser = createParser(config.parsingStrategy, config.propertiesList)
    val (brokerHost, brokerPort) = getBroker()
    val eventBus = MqttEventBus(brokerHost, brokerPort.toUInt())
    val input = parseMqttEndpoint(config.host)
    val inputEventBus = MqttEventBus(
        input.host,
        input.port.toUInt(),
        username = config.username.takeIf { config.hasUsername() },
        password = config.password.takeIf { config.hasPassword() },
        tls = input.tls,
    )
    val outputTopic = getTopic()
    inputEventBus.events(config.mqttOptions.topic)
        .map { it.toString(Charsets.UTF_8) }
        .flatMapConcat { parser(it).asFlow() }
        .map { Pair(it.first, buildEvent(it.second)) }
        .map { (a, b) -> a to b.with { event { endToEndId = b.id } } }
        .collect { eventBus.publish("$outputTopic/${it.first}", it.second.toByteArray()) }
}
