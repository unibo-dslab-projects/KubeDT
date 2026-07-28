package eu.eutampieri.dsddt.digitaltwin

import eu.eutampieri.dsddt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.dsddt.common.proto.Event
import kotlinx.coroutines.flow.SharedFlow

object EventsSingleton {
    private var events: SharedFlow<Pair<DigitalTwinConfiguration.Property, Event>>? = null
    fun get(): SharedFlow<Pair<DigitalTwinConfiguration.Property, Event>>? {
        return this.events
    }
    fun set(f: SharedFlow<Pair<DigitalTwinConfiguration.Property, Event>>) {
        if(this.events == null) {
            this.events = f
        } else {
            throw IllegalStateException("Singleton has already been set.")
        }
    }
}