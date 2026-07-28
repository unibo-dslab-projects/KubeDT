package eu.eutampieri.dsddt.sources.common

import eu.eutampieri.dsddt.common.EventBuilder
import eu.eutampieri.dsddt.common.PublishableValuesList
import eu.eutampieri.dsddt.common.Value
import eu.eutampieri.dsddt.common.ValueParsers
import eu.eutampieri.dsddt.common.ValueType
import eu.eutampieri.dsddt.common.proto.Event
import eu.eutampieri.dsddt.common.proto.ParsingStrategy
import eu.eutampieri.dsddt.common.proto.SourceConfiguration
import eu.eutampieri.dsddt.common.with
import eu.eutampieri.dsddt.ast.proto.Type

/**
 * Creates a parser that filters values according to the provided configuration.
 * If `strategy` is `JSON_OBJECT`, then all values defined in `propertiesList` will be extracted
 * from the provided JSON object. If there's a type mismatch, the value will be discarded.
 * When `strategy` is `SINGLE_VALUE`, a value will be extracted using a parser according to the
 * provided type.
 */
fun createParser(strategy: ParsingStrategy, propertiesList: List<SourceConfiguration.Property>): (String) -> PublishableValuesList {
    return when(strategy) {
        ParsingStrategy.JSON_OBJECT -> ValueParsers.json(propertiesList.mapNotNull {
            val valueType = when(it.type) {
                Type.INT -> ValueType.Int
                Type.FLOAT -> ValueType.Double
                Type.BOOL -> ValueType.Boolean
                Type.STRING -> ValueType.String
                Type.UNRECOGNIZED -> null
            }
            valueType?.let { v -> Pair(it.name, v) }
        })
        ParsingStrategy.SINGLE_VALUE -> {
            val firstProperty = propertiesList.first()
            val name = firstProperty.name
            val parser = when(firstProperty.type) {
                Type.INT -> ValueParsers.stringToLong
                Type.FLOAT -> ValueParsers.stringToDouble
                Type.BOOL -> ValueParsers.stringToBoolean
                Type.STRING -> ValueParsers.fromString
                Type.UNRECOGNIZED -> TODO()
            }
            { ValueParsers.toPublishable(name, parser(it)) }
        }
        ParsingStrategy.UNRECOGNIZED -> TODO()
    }
}

fun buildEvent(value: Value<*>): Event {
    return EventBuilder.emptyEvent()
        .with(EventBuilder.value(value))
        .with(EventBuilder.randomId)
        .with(EventBuilder.currentTimestamp)
        .with(EventBuilder.producer("50be4d93-bf13-4f8a-aff2-0ee0d3f0cc93")) // FIXME
}