package eu.eutampieri.dsddt.sources.expression

import Storage
import eu.eutampieri.dsddt.common.*
import eu.eutampieri.dsddt.common.proto.Event
import eu.eutampieri.dsddt.common.proto.event
import eu.eutampieri.dsddt.sources.common.buildEvent
import eu.eutampieri.dsddt.sources.expression.evaluator.Evaluator.evaluate
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.runBlocking

fun extractValue(event: Event): Value<*> {
    return if(event.hasIntValue()) {
        LongValue(event.getIntValue())
    } else if (event.hasBooleanValue()) {
        BooleanValue(event.getBooleanValue())
    } else if (event.hasDoubleValue()) {
        DoubleValue(event.getDoubleValue())
    } else {
        throw IllegalArgumentException("Invalid event type: $event")
    }
}

@OptIn(ExperimentalCoroutinesApi::class)
fun main() = runBlocking {
    val config = getEvaluatorConfig()
    assert(config.hasExpression())
    val topic = getTopic()

    val eventBus = MqttEventBus("192.168.1.9", 1883u)
    val storage = Storage()
    config.contextMap.entries
        .map { (key, value) -> eventBus.events(value).map { key to it } }
        .fold(emptyFlow<Pair<String, ByteArray>>()) { accumulator, value -> merge(accumulator, value) }
        .map { (key, value) -> key to Event.parseFrom(value) }
        .map { (key, value) -> key to (extractValue(value) to value.endToEndId) }
        .map { (key, value) ->
            storage.update(key, value.first)
            (storage.entries as Map<String, Value<Any>>) to value.second
        }
        .map { evaluate(config.expression, it.first) to it.second }
        // Counterintuitive but useful: allows us to see which change updated the expression's value
        .map { buildEvent(it.first).with { event { endToEndId = it.second } } }
        .collect { eventBus.publish(topic, it.toByteArray()) }
}