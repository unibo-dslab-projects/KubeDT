import eu.eutampieri.kubedt.common.DoubleValue
import eu.eutampieri.kubedt.common.LongValue
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class StorageTest {
    @Test
    fun `the store is initially empty`() {
        val store = Storage()
        assertTrue(store.isEmpty())
    }

    @Test
    fun `inserting an item causes the store to not be empty`() {
        val store = Storage()
        store.update("test", LongValue(123))
        assertFalse(store.isEmpty())
    }

    @Test
    fun `inserting an item causes it to appear in the storage's entries`() {
        val store = Storage()
        val key = "test"
        val value = LongValue(123)
        store.update(key, value)
        val entries = store.entries
        assertEquals(value, entries[key])
    }

    @Test
    fun `after inserting two values with the same key, only the second one is returned`() {
        val store = Storage()
        val key = "test"
        val firstValue = LongValue(123)
        val secondValue = LongValue(456)
        store.update(key, firstValue)
        store.update(key, secondValue)
        val entries = store.entries
        assertEquals(secondValue, entries[key])
    }

    @Test
    fun `inserting two values with different type causes the second to be discarded`() {
        val store = Storage()
        val key = "test"
        val firstValue = LongValue(123)
        val secondValue = DoubleValue(456.0)
        store.update(key, firstValue)
        store.update(key, secondValue)
        val entries = store.entries
        assertEquals(firstValue, entries[key])
    }
}
