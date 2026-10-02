package eu.eutampieri.dsddt.digitaltwin

import eu.eutampieri.dsddt.common.BooleanValue
import eu.eutampieri.dsddt.common.DoubleValue
import eu.eutampieri.dsddt.common.LongValue
import eu.eutampieri.dsddt.common.MqttEventBus
import eu.eutampieri.dsddt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.dsddt.common.proto.digitalTwinConfiguration
import eu.eutampieri.dsddt.common.proto.DigitalTwinConfigurationKt.property
import eu.eutampieri.dsddt.common.proto.Event
import io.ktor.server.application.*
import io.ktor.server.engine.*
import io.ktor.server.netty.*
import io.ktor.server.websocket.WebSockets
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.flow.shareIn
import kotlinx.coroutines.runBlocking

fun main() {
    val config = digitalTwinConfiguration {
        properties.add(property{
            name = "test"
            topic = "data"
        })
    }

    val storage = StorageSingleton.get()
    val bus = MqttEventBus("192.168.1.9", 1883U)
    val events = config.propertiesList
        .map { p -> bus.events("dsddt/" + p.topic).map { p to Event.parseFrom(it) } }
        .fold(emptyFlow<Pair<DigitalTwinConfiguration.Property, Event>>()) { accumulator, value -> merge(accumulator, value) }
        .shareIn(CoroutineScope(SupervisorJob() + Dispatchers.Default), SharingStarted.Lazily)

    EventsSingleton.set(events)

    embeddedServer(Netty, port = 1234, host = "0.0.0.0", module = Application::module)
        .start(wait = false)

    runBlocking {
        events.collect { (property, event) ->
            if(event.hasIntValue()) {
                storage.update(property.topic, LongValue(event.intValue))
            } else if(event.hasDoubleValue()) {
                storage.update(property.topic, DoubleValue(event.doubleValue))
            } else if(event.hasBooleanValue()) {
                storage.update(property.topic, BooleanValue(event.booleanValue))
            }
            println(storage.entries.toString())
        }
    }
}

fun Application.module() {
    install(WebSockets)
    configureRouting()
}
