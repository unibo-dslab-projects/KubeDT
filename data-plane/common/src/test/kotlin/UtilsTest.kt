package eu.eutampieri.kubedt.common

import kotlin.test.Test
import kotlin.test.assertContentEquals
import kotlin.test.assertEquals

class UtilsTest {
    @Test
    fun `parseUUID() correctly parses an UUID`() {
        val uuid = "7ed1ff26-6f5c-4228-90b9-c4c64c759c37"
        val expectedUuid = byteArrayOf(0x7e,
            0xd1.toByte(), 0xff.toByte(), 0x26, 0x6f, 0x5c, 0x42, 0x28,
            0x90.toByte(), 0xb9.toByte(), 0xc4.toByte(), 0xc6.toByte(), 0x4c, 0x75, 0x9c.toByte(), 0x37 )
        val parsedUUID = Utils.parseUUID(uuid)
        assertContentEquals(expectedUuid, parsedUUID)
    }

}