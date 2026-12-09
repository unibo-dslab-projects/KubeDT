package eu.eutampieri.kubedt.common

interface Value<T> {
    val value: T
}

data class LongValue(override val value: Long) : Value<Long>

data class DoubleValue(override val value: Double) : Value<Double>

data class BooleanValue(override val value: Boolean) : Value<Boolean>

data class StringValue(override val value: String) : Value<String>
