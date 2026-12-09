package expressions

import (
	"errors"
	"fmt"

	"unibo-dslab-projects.github.io/kubedt/proto"
)

type ExpressionType int

const (
	TypeBool ExpressionType = iota
	TypeFloat
	TypeInt
	// Strings can be carried by Sources and slots, but no expression operates on them.
	TypeString
	TypeInvalid = 99
)

func (expressionType ExpressionType) ToProtobuf() *proto.Type {
	switch expressionType {
	case TypeBool:
		t := proto.Type_BOOL
		return &t
	case TypeFloat:
		t := proto.Type_FLOAT
		return &t
	case TypeInt:
		t := proto.Type_INT
		return &t
	case TypeString:
		t := proto.Type_STRING
		return &t
	}
	panic("unknown expression type")
}

func (expressionType ExpressionType) ToString() string {
	if expressionType == TypeInvalid {
		return "invalid"
	}
	return typeToString(*expressionType.ToProtobuf())
}

func typeToString(t proto.Type) string {
	if t == proto.Type_BOOL {
		return "bool"
	} else if t == proto.Type_INT {
		return "int"
	} else if t == proto.Type_FLOAT {
		return "float"
	} else if t == proto.Type_STRING {
		return "string"
	} else {
		return "unknown"
	}
}

func supertype(first proto.Type, second proto.Type) (ExpressionType, error) {
	if first == proto.Type_INT && second == proto.Type_INT {
		return TypeInt, nil
	} else if first == proto.Type_FLOAT && second == proto.Type_FLOAT {
		return TypeFloat, nil
	} else if first == proto.Type_BOOL && second == proto.Type_BOOL {
		return TypeBool, nil
	} else if (first == proto.Type_INT && second == proto.Type_FLOAT) || (first == proto.Type_FLOAT && second == proto.Type_INT) {
		return TypeFloat, nil
	} else {
		return -1, errors.New(fmt.Sprintf("cannot find a supertype between %s and %s!", typeToString(first), typeToString(second)))
	}
}

func numericSupertype(first proto.Type, second proto.Type) (ExpressionType, error) {
	supertype, err := supertype(first, second)
	if err != nil {
		return -1, err
	} else if supertype == TypeBool {
		return -1, errors.New("booleans are not allowed in this context")
	} else {
		return supertype, nil
	}
}

func isNumeric(t proto.Type) bool {
	return t == proto.Type_INT || t == proto.Type_FLOAT
}

func typecheckComparisonOperator(op string, first *proto.Expression, second *proto.Expression) (ExpressionType, error) {
	if !isNumeric(first.GetType()) {
		return -1, errors.New(fmt.Sprintf("first half of '%s' expression is not a number", op))
	}
	if !isNumeric(second.GetType()) {
		return -1, errors.New(fmt.Sprintf("second half of '%s' expression is not a number", op))
	}
	return TypeBool, nil
}

func sameTypeTypecheck(first *proto.Expression, second *proto.Expression) (ExpressionType, error) {
	firstType := first.GetType()
	secondType := second.GetType()
	if firstType == proto.Type_FLOAT && secondType == proto.Type_FLOAT {
		return TypeFloat, nil
	} else if firstType == proto.Type_BOOL && secondType == proto.Type_BOOL {
		return TypeBool, nil
	} else if firstType == proto.Type_INT && secondType == proto.Type_INT {
		return TypeInt, nil
	} else {
		return -1, errors.New("both sides of the expression must have the same type")
	}
}

func typecheckEqualityOperator(first *proto.Expression, second *proto.Expression) (ExpressionType, error) {
	_, err := sameTypeTypecheck(first, second)
	if err != nil {
		return -1, err
	}
	return TypeBool, nil
}

func typeCheckLogicOperator(op string, first *proto.Expression, second *proto.Expression) (ExpressionType, error) {
	t, err := sameTypeTypecheck(first, second)
	if t != TypeBool || err != nil {
		return -1, errors.New(fmt.Sprintf("'%s' requires two boolean operands, %s and %s provided.", op, typeToString(first.GetType()), typeToString(second.GetType())))
	} else {
		return TypeBool, nil
	}
}

func typecheckBifunc(kind proto.BiFunctionKind, first *proto.Expression, second *proto.Expression) (ExpressionType, error) {
	switch kind {
	case proto.BiFunctionKind_FUNCTION_PLUS:
		return numericSupertype(first.GetType(), second.GetType())
	case proto.BiFunctionKind_FUNCTION_MINUS:
		return numericSupertype(first.GetType(), second.GetType())
	case proto.BiFunctionKind_FUNCTION_TIMES:
		return numericSupertype(first.GetType(), second.GetType())
	case proto.BiFunctionKind_FUNCTION_DIV:
		return numericSupertype(first.GetType(), second.GetType())
	case proto.BiFunctionKind_FUNCTION_GREAT:
		return typecheckComparisonOperator(">", first, second)
	case proto.BiFunctionKind_FUNCTION_LESS:
		return typecheckComparisonOperator("<", first, second)
	case proto.BiFunctionKind_FUNCTION_GREAT_EQUAL:
		return typecheckComparisonOperator(">=", first, second)
	case proto.BiFunctionKind_FUNCTION_LESS_EQUAL:
		return typecheckComparisonOperator("<=", first, second)
	case proto.BiFunctionKind_FUNCTION_EQUALS:
		return typecheckEqualityOperator(first, second)
	case proto.BiFunctionKind_FUNCTION_NOT_EQUALS:
		return typecheckEqualityOperator(first, second)
	case proto.BiFunctionKind_FUNCTION_AND:
		return typeCheckLogicOperator("&&", first, second)
	case proto.BiFunctionKind_FUNCTION_OR:
		return typeCheckLogicOperator("||", first, second)
	case proto.BiFunctionKind_FUNCTION_POW:
		if isNumeric(first.GetType()) && isNumeric(second.GetType()) {
			return TypeFloat, nil
		} else {
			return -1, errors.New("pow requires two numeric operands")
		}
	case proto.BiFunctionKind_FUNCTION_ROOT:
		if first.GetType() == proto.Type_INT && isNumeric(second.GetType()) {
			return TypeFloat, nil
		} else {
			return -1, errors.New("root requires one integer and one numeric operand, in this order")
		}
	case proto.BiFunctionKind_FUNCTION_LOG:
		if isNumeric(first.GetType()) && isNumeric(second.GetType()) {
			return TypeFloat, nil
		} else {
			return -1, errors.New("pow requires two numeric operands")
		}
	default:
		return -1, errors.New(fmt.Sprintf("Type checking not yet implemented for BiFunc %d", kind))
	}
}

func createBifunc(kind proto.BiFunctionKind, first *proto.Expression, second *proto.Expression) (*proto.Expression, error) {
	resultingType, err := typecheckBifunc(kind, first, second)
	if err != nil {
		return nil, err
	}
	return proto.Expression_builder{
		Function: proto.FunctionCall_builder{
			Bi: proto.FunctionCall_BiFunction_builder{
				Kind:   &kind,
				First:  first,
				Second: second,
			}.Build(),
		}.Build(),
		Type: resultingType.ToProtobuf(),
	}.Build(), nil
}

func typecheckTrigonometricFunction(fn string, param *proto.Expression) (ExpressionType, error) {
	if isNumeric(param.GetType()) {
		return TypeFloat, nil
	} else {
		return -1, errors.New(fmt.Sprintf("%s requires a numeric operand", fn))
	}
}

func typecheckFunc(kind proto.SingleFunctionKind, param *proto.Expression) (ExpressionType, error) {
	switch kind {
	case proto.SingleFunctionKind_FUNCTION_NOT:
		if param.GetType() == proto.Type_BOOL {
			return TypeBool, nil
		} else {
			return -1, errors.New("negation requires boolean expression")
		}
	case proto.SingleFunctionKind_FUNCTION_SIN:
		return typecheckTrigonometricFunction("sin", param)
	case proto.SingleFunctionKind_FUNCTION_COS:
		return typecheckTrigonometricFunction("cos", param)
	case proto.SingleFunctionKind_FUNCTION_TAN:
		return typecheckTrigonometricFunction("tan", param)
	case proto.SingleFunctionKind_FUNCTION_ARCSIN:
		return typecheckTrigonometricFunction("arcsin", param)
	case proto.SingleFunctionKind_FUNCTION_ARCCOS:
		return typecheckTrigonometricFunction("arccos", param)
	case proto.SingleFunctionKind_FUNCTION_ARCTAN:
		return typecheckTrigonometricFunction("arctan", param)
	case proto.SingleFunctionKind_FUNCTION_SINH:
		return typecheckTrigonometricFunction("sinh", param)
	case proto.SingleFunctionKind_FUNCTION_COSH:
		return typecheckTrigonometricFunction("cosh", param)
	case proto.SingleFunctionKind_FUNCTION_TANH:
		return typecheckTrigonometricFunction("tanh", param)
	case proto.SingleFunctionKind_FUNCTION_ARCSINH:
		return typecheckTrigonometricFunction("arcsinh", param)
	case proto.SingleFunctionKind_FUNCTION_ARCCOSH:
		return typecheckTrigonometricFunction("arccosh", param)
	case proto.SingleFunctionKind_FUNCTION_ARCTANH:
		return typecheckTrigonometricFunction("arctanh", param)

	default:
		return -1, errors.New(fmt.Sprintf("Type checking not yet implemented for Func %d", kind))
	}
}

func createFunc(kind proto.SingleFunctionKind, param *proto.Expression) (*proto.Expression, error) {
	resultingType, err := typecheckFunc(kind, param)
	if err != nil {
		return nil, err
	}
	return proto.Expression_builder{
		Function: proto.FunctionCall_builder{
			Single: proto.FunctionCall_SingleFunction_builder{
				Kind:    &kind,
				Operand: param,
			}.Build(),
		}.Build(),
		Type: resultingType.ToProtobuf(),
	}.Build(), nil
}
