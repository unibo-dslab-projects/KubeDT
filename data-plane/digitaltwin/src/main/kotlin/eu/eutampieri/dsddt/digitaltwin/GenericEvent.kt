package eu.eutampieri.dsddt.digitaltwin

import kotlinx.serialization.Serializable

@Serializable
data class GenericEvent<T>(val property: String, val value: T)
