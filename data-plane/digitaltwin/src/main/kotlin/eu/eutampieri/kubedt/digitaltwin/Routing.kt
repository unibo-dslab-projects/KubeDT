package eu.eutampieri.kubedt.digitaltwin

import eu.eutampieri.kubedt.common.proto.Event
import io.ktor.http.HttpStatusCode
import io.ktor.server.application.*
import io.ktor.server.response.*
import io.ktor.server.routing.*
import io.ktor.server.websocket.webSocket
import io.ktor.websocket.send
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonPrimitive

fun Application.configureRouting() {
    routing {
        get("/data/{key}/currentState") {
            val key = call.parameters["key"]
            val data = StorageSingleton.get().entries
            if(data.contains(key)) {
                call.respondText(data[key]!!.value.toString())
            } else {
                call.respond(HttpStatusCode.NotFound, "Not found")
            }
        }
        webSocket("/events") {
            EventsSingleton.get()?.collect {
                val property = it.first.name
                val value = when(it.second.valueCase) {
                    Event.ValueCase.DOUBLE_VALUE -> JsonPrimitive(it.second.doubleValue)
                    Event.ValueCase.INT_VALUE -> JsonPrimitive(it.second.intValue)
                    Event.ValueCase.BOOLEAN_VALUE -> JsonPrimitive(it.second.booleanValue)
                    Event.ValueCase.STRING_VALUE -> JsonPrimitive(it.second.stringValue)
                    Event.ValueCase.VALUE_NOT_SET -> JsonNull
                }
                send(Json.encodeToString(GenericEvent(property, value)))
            }
        }
    }
}

