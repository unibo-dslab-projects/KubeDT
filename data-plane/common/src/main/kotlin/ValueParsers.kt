package eu.eutampieri.kubedt.common

import kotlinx.serialization.json.*

typealias ValueParser<T> = (String) -> Value<T>?
typealias PublishableValuesList = List<Pair<String, Value<*>>>

enum class ValueType {
    Int,
    Double,
    Boolean,
    String,
}

object ValueParsers {
    // Numeric and boolean parsers ignore surrounding whitespace, e.g. the trailing newline of an
    // HTTP body; strings are kept exactly as received.
    val stringToLong: ValueParser<Long> = { s ->
        val value = s.trim().toLongOrNull()
        value?.let { LongValue(it) }
    }

    val stringToDouble: ValueParser<Double> = { s ->
        val value = s.trim().toDoubleOrNull()
        value?.let { DoubleValue(it) }
    }

    val stringToBoolean: ValueParser<Boolean> = { s ->
        val value = s.trim().toBooleanStrictOrNull()
        value?.let { BooleanValue(it) }
    }

    val fromString: ValueParser<String> = { s ->
        StringValue(s)
    }

    fun toPublishable(topic: String, value: Value<*>?): PublishableValuesList {
        return if(value == null) {
            emptyList()
        } else {
            listOf(Pair(topic, value))
        }
    }

    fun json(keys: List<Pair<String, ValueType>>): (String) -> PublishableValuesList {
        return parse@{
            // SerializationException is an IllegalArgumentException: malformed or non-object bodies yield no values.
            val json = try {
                Json.decodeFromString<JsonObject>(it)
            } catch (e: IllegalArgumentException) {
                System.err.println("Discarding malformed JSON payload: ${e.message}")
                return@parse emptyList()
            }
            keys.mapNotNull { k ->
                val value = try {
                    when (k.second) {
                        ValueType.Int -> json[k.first]?.jsonPrimitive?.longOrNull?.let { x-> LongValue(x)}
                        ValueType.Double -> json[k.first]?.jsonPrimitive?.doubleOrNull?.let { x-> DoubleValue(x) }
                        ValueType.Boolean -> json[k.first]?.jsonPrimitive?.booleanOrNull?.let { x-> BooleanValue(x) }
                        ValueType.String -> json[k.first]?.jsonPrimitive?.contentOrNull?.let { x-> StringValue(x) }
                    }
                } catch (_: IllegalArgumentException) {
                    null
                }
                value?.let { v -> Pair(k.first, v) }
            }
        }
    }
}