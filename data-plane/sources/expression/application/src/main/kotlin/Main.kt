package eu.eutampieri.kubedt.sources.expression

import Storage
import eu.eutampieri.kubedt.ast.proto.Expression
import eu.eutampieri.kubedt.common.*
import eu.eutampieri.kubedt.common.proto.Event
import eu.eutampieri.kubedt.common.proto.event
import eu.eutampieri.kubedt.sources.common.buildEvent
import eu.eutampieri.kubedt.sources.expression.evaluator.Evaluator.evaluate
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.runBlocking

/** For each variable, the computed properties whose expressions read it. */
typealias Graph = Map<String, List<String>>

/** Each computed property, by name: the topic its values are published on, and its expression. */
typealias Properties = Map<String, Pair<String, Expression>>

fun extractValue(event: Event): Value<*> {
    return if (event.hasIntValue()) {
        LongValue(event.getIntValue())
    } else if (event.hasBooleanValue()) {
        BooleanValue(event.getBooleanValue())
    } else if (event.hasDoubleValue()) {
        DoubleValue(event.getDoubleValue())
    } else {
        throw IllegalArgumentException("Invalid event type: $event")
    }
}

/**
 * Evaluates [variable], if it is a computed property, then every property that depends on it,
 * storing each new value. Returns the topic of each evaluated property, with its value or why
 * it could not be computed (e.g. an integer division by zero).
 */
fun evaluateDependencies(
    variable: String,
    graph: Graph,
    storage: Storage,
    properties: Properties,
): List<Pair<String, Result<Value<*>>>> {
    val updates = mutableListOf<Pair<String, Result<Value<*>>>>()
    properties[variable]?.let { (topic, expression) ->
        val value: Result<Value<*>> = try {
            @Suppress("UNCHECKED_CAST")
            Result.success(evaluate(expression, storage.entries as Map<String, Value<Any>>))
        } catch (e: RuntimeException) {
            Result.failure(e)
        }
        value.onSuccess { storage.update(variable, it) }
        updates.add(topic to value)
    }
    graph[variable]?.forEach { updates.addAll(evaluateDependencies(it, graph, storage, properties)) }
    return updates
}

fun main() = runBlocking {
    val config = getEvaluatorConfig()
    val properties: Properties = config.propertyList.associate { it.name to (it.topic to it.expression) }
    val graph: Graph = config.dependenciesList.groupBy({ it.dependsOn }, { it.dependant })
    val storage = Storage()

    val (brokerHost, brokerPort) = getBroker()
    val eventBus = MqttEventBus(brokerHost, brokerPort.toUInt())
    config.contextMap.entries
        .map { (key, value) -> eventBus.events(value).map { key to it } }
        .fold(emptyFlow<Pair<String, ByteArray>>()) { acc, v -> merge(acc, v) }
        .mapNotNull { (key, payload) ->
            try {
                val event = Event.parseFrom(payload)
                Triple(key, extractValue(event), event.endToEndId)
            } catch (e: Exception) {
                // InvalidProtocolBufferException or an event without a supported value: skip it.
                System.err.println("Discarding event for '$key': ${e.message}")
                null
            }
        }
        .collect { (variable, value, endToEndId) ->
            storage.update(variable, value)
            for ((topic, result) in evaluateDependencies(variable, graph, storage, properties)) {
                result
                    .onSuccess {
                        val event = buildEvent(it).with { event { this.endToEndId = endToEndId } }
                        eventBus.publish(topic, event.toByteArray())
                    }
                    .onFailure { System.err.println("Discarding evaluation of $topic: ${it.message}") }
            }
        }
}
