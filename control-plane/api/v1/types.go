package v1

import "unibo-dslab-projects.github.io/kubedt/expressions"

// +kubebuilder:validation:Enum=Int;Float;Boolean;String
type ValueType string

const (
	IntType     ValueType = "Int"
	StringType  ValueType = "String"
	BooleanType ValueType = "Boolean"
	FloatType   ValueType = "Float"
)

func (v ValueType) ToAst() expressions.ExpressionType {
	if v == IntType {
		return expressions.TypeInt
	} else if v == FloatType {
		return expressions.TypeFloat
	} else if v == BooleanType {
		return expressions.TypeBool
	} else if v == StringType {
		return expressions.TypeString
	} else {
		return expressions.TypeInvalid
	}
}

func FromAst(expressionType expressions.ExpressionType) ValueType {
	if expressionType == expressions.TypeBool {
		return BooleanType
	} else if expressionType == expressions.TypeFloat {
		return FloatType
	} else if expressionType == expressions.TypeInt {
		return IntType
	} else if expressionType == expressions.TypeString {
		return StringType
	}
	panic("found invalid type")
}
