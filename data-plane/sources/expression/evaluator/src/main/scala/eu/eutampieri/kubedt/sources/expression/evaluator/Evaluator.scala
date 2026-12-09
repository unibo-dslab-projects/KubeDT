package eu.eutampieri.kubedt.sources.expression.evaluator

import eu.eutampieri.kubedt.ast.proto.{BiFunctionKind, Constant, Expression, SingleFunctionKind}
import eu.eutampieri.kubedt.common.{BooleanValue, DoubleValue, LongValue, StringValue, Value}

import java.lang
import scala.jdk.CollectionConverters.*

object Evaluator:
  def evaluate(expression: Expression, context: java.util.Map[String, Value[Any]]): Value[? >: lang.Double & lang.Long & lang.Boolean] =
    typedEvaluate(expression, context.asScala.toMap).toKotlin

  private def typedEvaluate(expression: Expression, context: Map[String, Value[Any]]): TreeValue =
    expression.getExpressionCase match
      case Expression.ExpressionCase.FUNCTION =>
        if expression.getFunction.hasBi then
          val function = expression.getFunction.getBi
          val first = typedEvaluate(function.getFirst, context)
          val second = typedEvaluate(function.getSecond, context)
          function.getKind match {
            case BiFunctionKind.FUNCTION_PLUS => first + second
            case BiFunctionKind.FUNCTION_MINUS => first - second
            case BiFunctionKind.FUNCTION_TIMES => first * second
            case BiFunctionKind.FUNCTION_DIV => first / second
            case BiFunctionKind.FUNCTION_GREAT => first > second
            case BiFunctionKind.FUNCTION_LESS => first < second
            case BiFunctionKind.FUNCTION_GREAT_EQUAL => first >= second
            case BiFunctionKind.FUNCTION_LESS_EQUAL => first <= second
            case BiFunctionKind.FUNCTION_EQUALS => first === second
            case BiFunctionKind.FUNCTION_NOT_EQUALS => first !== second
            case BiFunctionKind.FUNCTION_AND => first && second
            case BiFunctionKind.FUNCTION_OR => first || second
            case BiFunctionKind.FUNCTION_POW => first ** second
            case BiFunctionKind.FUNCTION_ROOT => first root second
            case BiFunctionKind.FUNCTION_LOG => first log second
            case BiFunctionKind.UNRECOGNIZED => ???
          }
        else if expression.getFunction.hasSingle then
          val function = expression.getFunction.getSingle
          val operand = typedEvaluate(expression.getFunction.getSingle.getOperand, context)
          function.getKind match {
            case SingleFunctionKind.FUNCTION_NOT => operand.not()
            case SingleFunctionKind.FUNCTION_SIN => operand.sin()
            case SingleFunctionKind.FUNCTION_COS => operand.cos()
            case SingleFunctionKind.FUNCTION_TAN => operand.tan()
            case SingleFunctionKind.FUNCTION_ARCSIN => operand.arcsin()
            case SingleFunctionKind.FUNCTION_ARCCOS => operand.arccos()
            case SingleFunctionKind.FUNCTION_ARCTAN => operand.arctan()
            case SingleFunctionKind.FUNCTION_SINH => operand.sinh()
            case SingleFunctionKind.FUNCTION_COSH => operand.cosh()
            case SingleFunctionKind.FUNCTION_TANH => operand.tanh()
            case SingleFunctionKind.FUNCTION_ARCSINH => operand.arcsinh()
            case SingleFunctionKind.FUNCTION_ARCCOSH => operand.arccosh()
            case SingleFunctionKind.FUNCTION_ARCTANH => operand.arctanh()
            case SingleFunctionKind.UNRECOGNIZED => ???
          }
        else
          ???
      case Expression.ExpressionCase.IMMEDIATE =>
        val immediate = expression.getImmediate
        if immediate.hasInteger then
          TreeValue.Int(immediate.getInteger)
        else if immediate.hasFloat then
          TreeValue.Float(immediate.getFloat)
        else
          ???
      case Expression.ExpressionCase.VARIABLE =>
        val name = expression.getVariable.getName
        context.get(name) match {
          case Some(value: LongValue) => TreeValue.Int(value.getValue)
          case Some(value: DoubleValue) => TreeValue.Float(value.getValue)
          case Some(value: BooleanValue) => TreeValue.Bool(value.getValue)
          case Some(value: StringValue) =>
            throw new IllegalArgumentException(s"Variable $name is a string, which expressions do not support")
          case Some(value) => throw new IllegalArgumentException(s"Variable $name has unsupported value $value")
          case None => throw new NoSuchElementException(s"Variable $name has no value")
        }
      case Expression.ExpressionCase.CONSTANT =>
        expression.getConstant match {
          case Constant.E => TreeValue.Float(scala.math.E)
          case Constant.PI => TreeValue.Float(scala.math.Pi)
          case Constant.UNRECOGNIZED => ???
        }
      case Expression.ExpressionCase.EXPRESSION_NOT_SET => ???
