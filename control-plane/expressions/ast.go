package expressions

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/antlr4-go/antlr/v4"
	"unibo-dslab-projects.github.io/dsddt/proto"
)

type ExpressionVisitorImpl struct {
	BaseExpressionVisitor
	Variables     map[string]ExpressionType
	UsedVariables []string
}

func (v *ExpressionVisitorImpl) Visit(tree antlr.ParseTree) (*proto.Expression, error) {
	switch val := tree.(type) {
	case *RuleContext:
		return v.VisitRule(val)
	case *FnContext:
		return v.VisitFn(val)
	case *WrappedContext:
		return v.VisitWrapped(val)
	case *ImmediateContext:
		return v.VisitImmediate(val)
	case *MulDivContext:
		return v.VisitMulDiv(val)
	case *SumSubContext:
		return v.VisitSumSub(val)
	case *ComparisonContext:
		return v.VisitComparison(val)
	case *EqualityContext:
		return v.VisitEquality(val)
	case *AndContext:
		return v.VisitAnd(val)
	case *OrContext:
		return v.VisitOr(val)
	case *NotContext:
		return v.VisitNot(val)
	case *VarContext:
		return v.VisitVar(val)
	case *ConstContext:
		return v.VisitConst(val)
	case *ConstantContext:
		return v.VisitConstant(val)
	case *ExpContext:
		return v.VisitExp(val)
	case *RootContext:
		return v.VisitRoot(val)
	case *LogContext:
		return v.VisitLog(val)
	case *SinContext:
		return v.VisitSin(val)
	case *CosContext:
		return v.VisitCos(val)
	case *TanContext:
		return v.VisitTan(val)
	case *ArcsinContext:
		return v.VisitArcsin(val)
	case *ArccosContext:
		return v.VisitArccos(val)
	case *ArctanContext:
		return v.VisitArctan(val)
	case *SinhContext:
		return v.VisitSinh(val)
	case *CoshContext:
		return v.VisitCosh(val)
	case *TanhContext:
		return v.VisitTanh(val)
	case *ArcsinhContext:
		return v.VisitArcsinh(val)
	case *ArccoshContext:
		return v.VisitArccosh(val)
	case *ArctanhContext:
		return v.VisitArctanh(val)

	default:
		return nil, errors.New(fmt.Sprintf("Cannot parse '%s'", val.GetText()))
	}
}

func (v *ExpressionVisitorImpl) VisitRule(ctx *RuleContext) (*proto.Expression, error) {
	println("In RuleContext")
	return v.Visit(ctx.Expression())
}
func (v *ExpressionVisitorImpl) VisitFn(ctx *FnContext) (*proto.Expression, error) {
	println("In FnContext")
	return v.Visit(ctx.Function())
}
func (v *ExpressionVisitorImpl) VisitWrapped(ctx *WrappedContext) (*proto.Expression, error) {
	println("In WrappedContext")
	return v.Visit(ctx.Expression())
}
func (v *ExpressionVisitorImpl) VisitImmediate(ctx *ImmediateContext) (*proto.Expression, error) {
	println("In ImmediateContext")
	numStr := ""
	var immediate *proto.Expression
	if ctx.MINUS() != nil {
		numStr += "-"
	}
	if ctx.NUMBER() != nil {
		numStr += ctx.NUMBER().GetText()
		num, err := strconv.ParseInt(numStr, 10, 64)
		if err != nil {
			return nil, err
		}
		immediate = proto.Expression_builder{
			Type: TypeInt.ToProtobuf(),
			Immediate: proto.Immediate_builder{
				Integer: &num,
			}.Build(),
		}.Build()
	} else if ctx.DECIMAL() != nil {
		numStr += ctx.DECIMAL().GetText()
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return nil, err
		}
		immediate = proto.Expression_builder{
			Type: TypeFloat.ToProtobuf(),
			Immediate: proto.Immediate_builder{
				Float: &num,
			}.Build(),
		}.Build()
	}
	return immediate, nil
}

// binary type-checks and builds the operation kind applied to the two operands of ctx.
func (v *ExpressionVisitorImpl) binary(ctx interface{ Expression(int) IExpressionContext }, kind proto.BiFunctionKind) (*proto.Expression, error) {
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(kind, left, right)
}

// binaryKinds maps the operator tokens of the merged binary alternatives to their operation.
var binaryKinds = map[int]proto.BiFunctionKind{
	ExpressionParserTIMES: proto.BiFunctionKind_FUNCTION_TIMES,
	ExpressionParserDIV:   proto.BiFunctionKind_FUNCTION_DIV,
	ExpressionParserPLUS:  proto.BiFunctionKind_FUNCTION_PLUS,
	ExpressionParserMINUS: proto.BiFunctionKind_FUNCTION_MINUS,
	ExpressionParserGREAT: proto.BiFunctionKind_FUNCTION_GREAT,
	ExpressionParserLESS:  proto.BiFunctionKind_FUNCTION_LESS,
	ExpressionParserGE:    proto.BiFunctionKind_FUNCTION_GREAT_EQUAL,
	ExpressionParserLE:    proto.BiFunctionKind_FUNCTION_LESS_EQUAL,
	ExpressionParserEQ:    proto.BiFunctionKind_FUNCTION_EQUALS,
	ExpressionParserNE:    proto.BiFunctionKind_FUNCTION_NOT_EQUALS,
}

func (v *ExpressionVisitorImpl) binaryOp(ctx interface{ Expression(int) IExpressionContext }, op antlr.Token) (*proto.Expression, error) {
	kind, ok := binaryKinds[op.GetTokenType()]
	if !ok {
		return nil, fmt.Errorf("unknown operator '%s'", op.GetText())
	}
	return v.binary(ctx, kind)
}

func (v *ExpressionVisitorImpl) VisitMulDiv(ctx *MulDivContext) (*proto.Expression, error) {
	return v.binaryOp(ctx, ctx.GetOp())
}
func (v *ExpressionVisitorImpl) VisitSumSub(ctx *SumSubContext) (*proto.Expression, error) {
	return v.binaryOp(ctx, ctx.GetOp())
}
func (v *ExpressionVisitorImpl) VisitComparison(ctx *ComparisonContext) (*proto.Expression, error) {
	return v.binaryOp(ctx, ctx.GetOp())
}
func (v *ExpressionVisitorImpl) VisitEquality(ctx *EqualityContext) (*proto.Expression, error) {
	return v.binaryOp(ctx, ctx.GetOp())
}
func (v *ExpressionVisitorImpl) VisitAnd(ctx *AndContext) (*proto.Expression, error) {
	println("In AndContext")
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(proto.BiFunctionKind_FUNCTION_AND, left, right)
}
func (v *ExpressionVisitorImpl) VisitOr(ctx *OrContext) (*proto.Expression, error) {
	println("In OrContext")
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(proto.BiFunctionKind_FUNCTION_OR, left, right)
}
func (v *ExpressionVisitorImpl) VisitNot(ctx *NotContext) (*proto.Expression, error) {
	println("In NotContext")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_NOT, param)
}
func (v *ExpressionVisitorImpl) VisitVar(ctx *VarContext) (*proto.Expression, error) {
	name := ctx.VAR().GetText()
	println("Found variable", name)
	variableType, ok := v.Variables[name]
	if !ok {
		return nil, fmt.Errorf("variable '%s' not found", name)
	}
	if !slices.Contains(v.UsedVariables, name) {
		v.UsedVariables = append(v.UsedVariables, name)
	}
	return proto.Expression_builder{
		Type:     variableType.ToProtobuf(),
		Variable: proto.Variable_builder{Name: &name}.Build(),
	}.Build(), nil
}
func (v *ExpressionVisitorImpl) VisitConst(ctx *ConstContext) (*proto.Expression, error) {
	println("In ConstContext")
	return v.Visit(ctx.Constant())
}
func (v *ExpressionVisitorImpl) VisitConstant(ctx *ConstantContext) (*proto.Expression, error) {
	var constant proto.Constant
	if ctx.E() != nil {
		constant = proto.Constant_E
	} else if ctx.PI() != nil {
		constant = proto.Constant_PI
	}
	return proto.Expression_builder{
		Type:     TypeFloat.ToProtobuf(),
		Constant: &constant,
	}.Build(), nil
}
func (v *ExpressionVisitorImpl) VisitExp(ctx *ExpContext) (*proto.Expression, error) {
	println("In ExpContext")
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(proto.BiFunctionKind_FUNCTION_POW, left, right)
}
func (v *ExpressionVisitorImpl) VisitRoot(ctx *RootContext) (*proto.Expression, error) {
	println("In RootContext")
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(proto.BiFunctionKind_FUNCTION_ROOT, left, right)
}
func (v *ExpressionVisitorImpl) VisitLog(ctx *LogContext) (*proto.Expression, error) {
	println("In LogContext")
	left, err := v.Visit(ctx.Expression(0))
	if err != nil {
		return nil, err
	}
	right, err := v.Visit(ctx.Expression(1))
	if err != nil {
		return nil, err
	}
	return createBifunc(proto.BiFunctionKind_FUNCTION_LOG, left, right)
}
func (v *ExpressionVisitorImpl) VisitSin(ctx *SinContext) (*proto.Expression, error) {
	println("In Sin")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_SIN, param)
}
func (v *ExpressionVisitorImpl) VisitCos(ctx *CosContext) (*proto.Expression, error) {
	println("In Cos")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_COS, param)
}
func (v *ExpressionVisitorImpl) VisitTan(ctx *TanContext) (*proto.Expression, error) {
	println("In Tan")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_TAN, param)
}
func (v *ExpressionVisitorImpl) VisitArcsin(ctx *ArcsinContext) (*proto.Expression, error) {
	println("In Arcsin")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCSIN, param)
}
func (v *ExpressionVisitorImpl) VisitArccos(ctx *ArccosContext) (*proto.Expression, error) {
	println("In Arccos")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCCOS, param)
}
func (v *ExpressionVisitorImpl) VisitArctan(ctx *ArctanContext) (*proto.Expression, error) {
	println("In Arctan")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCTAN, param)
}
func (v *ExpressionVisitorImpl) VisitSinh(ctx *SinhContext) (*proto.Expression, error) {
	println("In Sinh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_SINH, param)
}
func (v *ExpressionVisitorImpl) VisitCosh(ctx *CoshContext) (*proto.Expression, error) {
	println("In Cosh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_COSH, param)
}
func (v *ExpressionVisitorImpl) VisitTanh(ctx *TanhContext) (*proto.Expression, error) {
	println("In Tanh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCTANH, param)
}
func (v *ExpressionVisitorImpl) VisitArcsinh(ctx *ArcsinhContext) (*proto.Expression, error) {
	println("In Arcsinh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCSINH, param)
}
func (v *ExpressionVisitorImpl) VisitArccosh(ctx *ArccoshContext) (*proto.Expression, error) {
	println("In Arccosh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCCOSH, param)
}
func (v *ExpressionVisitorImpl) VisitArctanh(ctx *ArctanhContext) (*proto.Expression, error) {
	println("In Arctanh")
	param, err := v.Visit(ctx.Expression())
	if err != nil {
		return nil, err
	}
	return createFunc(proto.SingleFunctionKind_FUNCTION_ARCTANH, param)
}
