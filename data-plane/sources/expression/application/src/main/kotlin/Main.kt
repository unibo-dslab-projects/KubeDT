package eu.eutampieri.kubedt.sources.expression

import Storage
import com.google.protobuf.ByteString
import eu.eutampieri.kubedt.ast.proto.Property
import eu.eutampieri.kubedt.common.*
import eu.eutampieri.kubedt.common.proto.Event
import eu.eutampieri.kubedt.common.proto.event
import eu.eutampieri.kubedt.sources.common.buildEvent
import eu.eutampieri.kubedt.sources.expression.evaluator.Evaluator.evaluate
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.asFlow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.flatMap
import kotlinx.coroutines.flow.flatMapConcat
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.runBlocking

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

fun evaluateAll(propertyList: List<Property>): (Map<String, Value<Any>>, ByteString) -> List<Triple<String, Value<*>, ByteString>> {
    return {context, id -> propertyList.mapNotNull { p -> try {
        Triple(p.name, evaluate(p.expression, context), id)
    }  catch (e: RuntimeException) {
        // E.g. an integer division by zero: skip this result and keep evaluating later events.
        System.err.println("Discarding evaluation of ${p.name}: ${e.message}")
        null
    }}}
}

@OptIn(ExperimentalCoroutinesApi::class)
fun main() = runBlocking {
    val config = getEvaluatorConfig()

    val (brokerHost, brokerPort) = getBroker()
    val eventBus = MqttEventBus(brokerHost, brokerPort.toUInt())
    val storage = Storage()
    val evaluator = evaluateAll(config.propertyList)
    config.contextMap.entries
        .map { (key, value) -> eventBus.events(value).map { key to it } }
        .fold(emptyFlow<Pair<String, ByteArray>>()) { acc, v -> merge(acc, v) }
        .mapNotNull { (key, payload) ->
            try {
                val event = Event.parseFrom(payload)
                key to (extractValue(event) to event.endToEndId)
            } catch (e: Exception) {
                // InvalidProtocolBufferException or an event without a supported value: skip it.
                System.err.println("Discarding event for '$key': ${e.message}")
                null
            }
        }
        .map { (key, value) ->
            storage.update(key, value.first)
            (storage.entries as Map<String, Value<Any>>) to value.second
        }
        // Evaluate only once every variable has received a value.
        .filter { (entries, _) -> entries.keys.containsAll(config.contextMap.keys) }
        .flatMapConcat { (e, id) -> evaluator(e, id).asFlow() }
        .map { buildEvent(it.second).with { event { endToEndId = it.third } } to it.first }
        .collect { eventBus.publish(it.second, it.first.toByteArray()) }
}
