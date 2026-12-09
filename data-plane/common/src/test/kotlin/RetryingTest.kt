package eu.eutampieri.kubedt.common

import java.util.concurrent.CompletableFuture
import java.util.concurrent.ExecutionException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertIs

class RetryingTest {
    private class Refused : RuntimeException("refused")
    private class Broken : RuntimeException("broken")

    private fun failingTimes(times: Int, error: () -> Throwable): Pair<() -> CompletableFuture<String>, () -> Int> {
        var calls = 0
        val send = {
            calls++
            if (calls <= times) CompletableFuture.failedFuture(error()) else CompletableFuture.completedFuture("ok")
        }
        return send to { calls }
    }

    @Test
    fun `retries a refused attempt until it succeeds`() {
        val (send, calls) = failingTimes(2) { Refused() }
        val result = retrying("test", shouldRetry = { it is Refused }, delayMs = { 0 }, send = send).get()
        assertEquals("ok", result)
        assertEquals(3, calls())
    }

    @Test
    fun `does not retry other errors`() {
        val (send, calls) = failingTimes(1) { Broken() }
        val error = assertFailsWith<ExecutionException> {
            retrying("test", shouldRetry = { it is Refused }, delayMs = { 0 }, send = send).get()
        }
        assertIs<Broken>(error.cause)
        assertEquals(1, calls())
    }

    @Test
    fun `gives up once the delay reaches its maximum`() {
        val (send, calls) = failingTimes(Int.MAX_VALUE) { Refused() }
        val error = assertFailsWith<ExecutionException> {
            retrying(
                "test",
                shouldRetry = { it is Refused },
                delayMs = { if (it < 2) 0 else 30_000 },
                maxDelayMs = 30_000,
                send = send,
            ).get()
        }
        assertIs<RetriesExhausted>(error.cause)
        assertIs<Refused>(error.cause?.cause)
        assertEquals(3, calls())
    }

    @Test
    fun `backs off from 1s to 30s`() {
        assertEquals(listOf(1_000L, 2_000L, 4_000L, 8_000L, 16_000L, 30_000L, 30_000L), (0..6).map(::backoffMs))
    }
}
