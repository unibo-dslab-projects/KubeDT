package eu.eutampieri.kubedt.sources.expression.evaluator

import eu.eutampieri.kubedt.common.{BooleanValue, DoubleValue, LongValue, Value}

import java.lang

enum TreeValue:
  case Int(value: Long)
  case Float(value: Double)
  case Bool(value: Boolean)

  def toKotlin: Value[? >: lang.Double & lang.Long & lang.Boolean] =
    this match
      case Float(v) => DoubleValue(v)
      case Int(v) => LongValue(v)
      case Bool(v) => BooleanValue(v)

  private def numericOperator(longFn: (Long, Long) => Long, doubleFn: (Double, Double) => Double)(that: TreeValue): TreeValue =
    (this, that) match
      case (Int(x), Int(y)) => Int(longFn(x, y))
      case (Float(x), Float(y)) => Float(doubleFn(x, y))
      case (Float(x), Int(y)) => Float(doubleFn(x, y.toDouble))
      case (Int(x), Float(y)) => Float(doubleFn(x.toDouble, y))
      case _ => throw new IllegalArgumentException(s"Cannot apply numeric operator to $this and $that")

  private def comparisonOperator(longFn: (Long, Long) => Boolean, doubleFn: (Double, Double) => Boolean)(that: TreeValue): TreeValue =
    (this, that) match
      case (Int(x), Int(y)) => Bool(longFn(x, y))
      case (Float(x), Float(y)) => Bool(doubleFn(x, y))
      case (Float(x), Int(y)) => Bool(doubleFn(x, y.toDouble))
      case (Int(x), Float(y)) => Bool(doubleFn(x.toDouble, y))
      case _ => throw new IllegalArgumentException(s"Cannot apply numeric operator to $this and $that")

  private def boolOperator(fn: (Boolean, Boolean) => Boolean)(that: TreeValue): TreeValue =
    (this, that) match
      case (Bool(x), Bool(y)) => Bool(fn(x, y))
      case _ => throw new IllegalArgumentException(s"Cannot apply boolean operator to $this and $that")


  def +(that: TreeValue): TreeValue =
    numericOperator(_ + _, _ + _)(that)

  def -(that: TreeValue): TreeValue =
    numericOperator(_ - _, _ - _)(that)

  def *(that: TreeValue): TreeValue =
    numericOperator(_ * _, _ * _)(that)

  def /(that: TreeValue): TreeValue =
    numericOperator(_ / _, _ / _)(that)

  def >(that: TreeValue): TreeValue =
    comparisonOperator(_ > _, _ > _)(that)

  def <(that: TreeValue): TreeValue =
    comparisonOperator(_ < _, _ < _)(that)

  def >=(that: TreeValue): TreeValue =
    comparisonOperator(_ >= _, _ >= _)(that)

  def <=(that: TreeValue): TreeValue =
    comparisonOperator(_ <= _, _ <= _)(that)

  def ===(that: TreeValue): TreeValue =
    comparisonOperator(_ == _, _ == _)(that)

  def !==(that: TreeValue): TreeValue =
    comparisonOperator(_ != _, _ != _)(that)

  def &&(that: TreeValue): TreeValue =
    boolOperator(_ && _)(that)

  def ||(that: TreeValue): TreeValue =
    boolOperator(_ || _)(that)

  def **(that: TreeValue): TreeValue =
    val result: Double = (this, that) match
      case (Int(x), Int(y)) => scala.math.pow(x, y)
      case (Float(x), Float(y)) => scala.math.pow(x, y)
      case (Float(x), Int(y)) => scala.math.pow(x, y)
      case (Int(x), Float(y)) => scala.math.pow(x, y)
      case _ => throw new IllegalArgumentException(s"Cannot apply numeric operator to $this and $that")
    Float(result)

  def root(that: TreeValue): TreeValue =
    this ** (TreeValue.Float(1.0) / that)

  def log(that: TreeValue): TreeValue =
    val result: Double = (this, that) match
      case (Int(x), Int(y)) => scala.math.log(x) / scala.math.log(y)
      case (Float(x), Float(y)) => scala.math.log(x) / scala.math.log(y)
      case (Float(x), Int(y)) => scala.math.log(x) / scala.math.log(y)
      case (Int(x), Float(y)) => scala.math.log(x) / scala.math.log(y)
      case _ => throw new IllegalArgumentException(s"Cannot apply numeric operator to $this and $that")
    Float(result)

  private def toDouble: Double =
    this match {
      case Int(x) => x.toDouble
      case Float(x) => x
      case _ => throw new IllegalArgumentException(s"$this is not a number")
    }

  def not(): TreeValue =
    this match {
      case Bool(x) => Bool(!x)
      case _ => throw new IllegalArgumentException(s"Cannot negate $this")
    }

  private def trig(function: (Double) => Double): TreeValue =
    Float(function(this.toDouble))

  def sin(): TreeValue = trig(scala.math.sin)
  def cos(): TreeValue = trig(scala.math.cos)
  def tan(): TreeValue = trig(scala.math.tan)
  def arcsin(): TreeValue = trig(scala.math.asin)
  def arccos(): TreeValue = trig(scala.math.acos)
  def arctan(): TreeValue = trig(scala.math.atan)
  def sinh(): TreeValue = trig(scala.math.sinh)
  def cosh(): TreeValue = trig(scala.math.cosh)
  def tanh(): TreeValue = trig(scala.math.tanh)
  def arcsinh(): TreeValue = trig(x => scala.math.log(x + scala.math.sqrt(x * x + 1)))
  def arccosh(): TreeValue = trig(x => scala.math.log(x + scala.math.sqrt(x * x - 1)))
  def arctanh(): TreeValue = trig(x => scala.math.log((1 + x)/(1-x)) / 2)
