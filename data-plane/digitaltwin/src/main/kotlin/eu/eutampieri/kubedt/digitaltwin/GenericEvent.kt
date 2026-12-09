package eu.eutampieri.kubedt.digitaltwin

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonPrimitive

@Serializable
data class GenericEvent(val property: String, val value: JsonPrimitive)
