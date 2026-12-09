package eu.eutampieri.kubedt.digitaltwin

import eu.eutampieri.kubedt.common.proto.DigitalTwinConfiguration
import eu.eutampieri.kubedt.common.proto.Event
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