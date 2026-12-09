package eu.eutampieri.kubedt.common

import com.google.protobuf.ByteString
import com.google.protobuf.kotlin.toByteString
import eu.eutampieri.kubedt.common.proto.Event
import eu.eutampieri.kubedt.common.proto.event
import io.github.robsonkades.uuidv7.UUIDv7
import java.nio.ByteBuffer

typealias EventSetter = () -> Event

fun Event.with(fn: EventSetter): Event {
    fun withFallback(value: Long, default: Long): Long {
        return if(value == 0L) {
            default
        } else {
            value
        }
    }
    fun withFallback(value: ByteString, default: ByteString): ByteString {
        return if(value.isEmpty) {
            default
        } else {
            value
        }
    }
    val old = this
    val new = fn()
    return event {
        id = withFallback(new.id, old.id)
        producer = withFallback(new.producer, old.producer)
        if(new.hasDoubleValue()) {
            doubleValue = new.doubleValue
        } else if(new.hasIntValue()) {
            intValue = new.intValue
        } else if(new.hasBooleanValue()) {
            booleanValue = new.booleanValue
        } else if(new.hasStringValue()) {
            stringValue = new.stringValue
        } else if(old.hasDoubleValue()) {
            doubleValue = old.doubleValue
        } else if(old.hasIntValue()) {
            intValue = old.intValue
        } else if(old.hasBooleanValue()) {
            booleanValue = old.booleanValue
        } else if(old.hasStringValue()) {
            stringValue = old.stringValue
        }
        endToEndId = withFallback(new.endToEndId, old.endToEndId)
        timestamp = withFallback(new.timestamp, old.timestamp)
    }
}

object EventBuilder {
    fun emptyEvent(): Event {
        return event{}
    }

    val randomId: EventSetter = {
        val uuid = UUIDv7.randomUUID()
        val byteBuffer = ByteBuffer.allocate(16)
        byteBuffer.putLong(uuid.mostSignificantBits)
        byteBuffer.putLong(uuid.leastSignificantBits)
        event {
            id = byteBuffer.array().toByteString()
        }
    }

    fun producer(id: String): EventSetter {
        val parsed = Utils.parseUUID(id)
        return { event { producer = ByteString.copyFrom(parsed) } }
    }

    val currentTimestamp: EventSetter = {
        event { timestamp = System.currentTimeMillis() }
    }

    fun value(value: LongValue): EventSetter {
        return { event { intValue = value.value } }
    }

    fun value(value: DoubleValue): EventSetter {
        return { event { doubleValue = value.value } }
    }

    fun value(value: BooleanValue): EventSetter {
        return { event { booleanValue = value.value } }
    }

    fun value(value: StringValue): EventSetter {
        return { event { stringValue = value.value } }
    }

    fun value(value: Value<*>): EventSetter {
        return when (value) {
            is LongValue -> value(value)
            is DoubleValue -> value(value)
            is BooleanValue -> value(value)
            is StringValue -> value(value)
            else -> TODO()
        }
    }
}