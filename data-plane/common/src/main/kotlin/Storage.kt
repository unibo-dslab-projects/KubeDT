import eu.eutampieri.kubedt.common.Value

class Storage {
    private val data: MutableMap<String, Value<*>> = HashMap()
    val entries get() = this.data.toMap()
    fun isEmpty(): Boolean {
        return this.data.isEmpty()
    }

    fun update(key: String, value: Value<*>) {
        if(this.data.contains(key) && this.data[key]!!.javaClass != value.javaClass) {
            //TODO logging
            return
        }
        this.data[key] = value
    }
}

object StorageSingleton {
    private var storage: Storage? = null
    fun get(): Storage {
        if(this.storage == null) {
            this.storage = Storage()
        }
        return this.storage!!
    }
}