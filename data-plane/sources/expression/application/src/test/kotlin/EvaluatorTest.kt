package eu.eutampieri.kubedt.sources.expression

import eu.eutampieri.kubedt.ast.proto.BiFunctionKind
import eu.eutampieri.kubedt.ast.proto.Context
import eu.eutampieri.kubedt.ast.proto.Expression
import eu.eutampieri.kubedt.ast.proto.FunctionCall
import eu.eutampieri.kubedt.ast.proto.Immediate
import eu.eutampieri.kubedt.ast.proto.SingleFunctionKind
import eu.eutampieri.kubedt.ast.proto.Variable
import eu.eutampieri.kubedt.common.DoubleValue
import eu.eutampieri.kubedt.common.LongValue
import eu.eutampieri.kubedt.common.Value
import eu.eutampieri.kubedt.sources.expression.evaluator.Evaluator.evaluate
import kotlin.io.encoding.Base64
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class EvaluatorTest {
    private fun parseExpression(expression: String): Context? {
        val decoded = Base64.decode(expression)
        val message = Context.parseFrom(decoded)
        return message
    }

    @Test
    fun `single value returns itself`() {
        val expression = "CgYIABoCCAI=" // 2
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>())
        val expected: Value<*> = LongValue(2)
        assertEquals(expected, evaluated)
    }

    @Test
    fun `sum produces correct result`() {
        val expression = "ChgIABIUEhIIABIGCAAaAggCGgYIABoCCAI=" // 2 + 2
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>())
        val expected: Value<*> = LongValue(4)
        assertEquals(expected, evaluated)
    }

    @Test
    fun `subtraction produces correct result`() {
        val expression = "ChgIABIUEhIIARIGCAAaAggCGgYIABoCCAM=" // 2 - 3
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>())
        val expected: Value<*> = LongValue(-1)
        assertEquals(expected, evaluated)
    }

    @Test
    fun `multiplication produces correct result`() {
        val expression = "ChgIABIUEhIIAhIGCAAaAggCGgYIABoCCAM=" // 2 * 3
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>())
        val expected: Value<*> = LongValue(6)
        assertEquals(expected, evaluated)
    }

    @Test
    fun `division produces correct result`() {
        val expression = "ChgIABIUEhIIAxIGCAAaAggCGgYIABoCCAI=" // 2 / 2
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>())
        val expected: Value<*> = LongValue(1)
        assertEquals(expected, evaluated)
    }

    @Test
    fun `sin(pi)`() {
        val expression = "Cg4IARIKCggIARIECAEoAQ==" // sin(pi)
        val parsed = parseExpression(expression)
        val evaluated = evaluate(parsed!!.expression, mapOf<String, Value<Any>>()) as DoubleValue
        assertEquals(0.0, evaluated.value, 1e-6)
    }

    private fun variable(name: String): Expression =
        Expression.newBuilder().setVariable(Variable.newBuilder().setName(name)).build()

    private fun integer(value: Long): Expression =
        Expression.newBuilder().setImmediate(Immediate.newBuilder().setInteger(value)).build()

    private fun bi(kind: BiFunctionKind, first: Expression, second: Expression): Expression =
        Expression.newBuilder().setFunction(
            FunctionCall.newBuilder().setBi(
                FunctionCall.BiFunction.newBuilder()
                    .setKind(kind)
                    .setFirst(first)
                    .setSecond(second)
            )
        ).build()

    private fun times(first: Expression, second: Expression): Expression =
        bi(BiFunctionKind.FUNCTION_TIMES, first, second)

    @Test
    fun `variable returns its value`() {
        val evaluated = evaluate(variable("x"), mapOf("x" to LongValue(3) as Value<Any>))
        assertEquals(LongValue(3) as Value<*>, evaluated)
    }

    @Test
    fun `variables combine with immediates`() {
        val evaluated = evaluate(times(variable("x"), integer(2)), mapOf("x" to DoubleValue(1.5) as Value<Any>))
        assertEquals(DoubleValue(3.0) as Value<*>, evaluated)
    }

    @Test
    fun `missing variable throws`() {
        assertFailsWith<NoSuchElementException> {
            evaluate(variable("x"), mapOf<String, Value<Any>>())
        }
    }

    @Test
    fun `integer division by zero throws an exception`() {
        assertFailsWith<ArithmeticException> {
            evaluate(bi(BiFunctionKind.FUNCTION_DIV, variable("x"), integer(0)), mapOf("x" to LongValue(1) as Value<Any>))
        }
    }

    @Test
    fun `negating a number throws IllegalArgumentException`() {
        val not = Expression.newBuilder().setFunction(
            FunctionCall.newBuilder().setSingle(
                FunctionCall.SingleFunction.newBuilder()
                    .setKind(SingleFunctionKind.FUNCTION_NOT)
                    .setOperand(integer(1))
            )
        ).build()
        assertFailsWith<IllegalArgumentException> { evaluate(not, mapOf<String, Value<Any>>()) }
    }
}
