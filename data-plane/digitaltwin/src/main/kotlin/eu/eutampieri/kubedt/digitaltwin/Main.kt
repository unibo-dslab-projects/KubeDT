package eu.eutampieri.kubedt.digitaltwin

import eu.eutampieri.kubedt.common.BooleanValue
import eu.eutampieri.kubedt.common.DoubleValue
import eu.eutampieri.kubedt.common.LongValue
import eu.eutampieri.kubedt.common.MqttEventBus
import eu.eutampieri.kubedt.common.StringValue
import eu.eutampieri.kubedt.common.getBroker
import eu.eutampieri.kubedt.common.getDigitalTwinConfig
import eu.eutampieri.kubedt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.kubedt.common.proto.Event
import com.google.protobuf.InvalidProtocolBufferException
import io.ktor.server.application.*
import io.ktor.server.engine.*
import io.ktor.server.netty.*
import io.ktor.server.websocket.WebSockets
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.flow.shareIn
import kotlinx.coroutines.runBlocking

fun main() {
    val config = getDigitalTwinConfig()

    val storage = StorageSingleton.get()
    val (brokerHost, brokerPort) = getBroker()
    val bus = MqttEventBus(brokerHost, brokerPort.toUInt())
    val events = config.propertiesList
        .map { p ->
            bus.events(p.topic).mapNotNull { payload ->
                try {
                    p to Event.parseFrom(payload)
                } catch (e: InvalidProtocolBufferException) {
                    System.err.println("Discarding malformed event for '${p.name}': ${e.message}")
                    null
                }
            }
        }
        .fold(emptyFlow<Pair<DigitalTwinConfiguration.Property, Event>>()) { acc, v -> merge(acc, v) }
        .shareIn(CoroutineScope(SupervisorJob() + Dispatchers.Default), SharingStarted.Lazily)

    EventsSingleton.set(events)

    embeddedServer(Netty, port = 1234, host = "0.0.0.0", module = Application::module)
        .start(wait = false)

    runBlocking {
        events.collect { (property, event) ->
            if (event.hasIntValue()) {
                storage.update(property.name, LongValue(event.intValue))
            } else if (event.hasDoubleValue()) {
                storage.update(property.name, DoubleValue(event.doubleValue))
            } else if (event.hasBooleanValue()) {
                storage.update(property.name, BooleanValue(event.booleanValue))
            } else if (event.hasStringValue()) {
                storage.update(property.name, StringValue(event.stringValue))
            } else {
                System.err.println("Unknown event received!")
            }
        }
    }
}

fun Application.module() {
    install(WebSockets)
    configureRouting()
}
