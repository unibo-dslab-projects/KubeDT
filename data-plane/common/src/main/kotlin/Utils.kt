package eu.eutampieri.kubedt.common

object Utils {
    fun parseUUID(uuid: String): ByteArray {
        return uuid
            .replace("-", "")
            .chunked(2)
            .map { x -> x.toUByte(16) }
            .map {x -> x.toByte()}
            .toByteArray()
    }
}