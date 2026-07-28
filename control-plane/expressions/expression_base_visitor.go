// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions // Expression
import "github.com/antlr4-go/antlr/v4"

type BaseExpressionVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseExpressionVisitor) VisitRule(ctx *RuleContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitSub(ctx *SubContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitOr(ctx *OrContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitConst(ctx *ConstContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitMul(ctx *MulContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitVar(ctx *VarContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitFn(ctx *FnContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitSum(ctx *SumContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitLess(ctx *LessContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitEq(ctx *EqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitGreat(ctx *GreatContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitDiv(ctx *DivContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitNot(ctx *NotContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitImmediate(ctx *ImmediateContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitAnd(ctx *AndContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitNe(ctx *NeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitLe(ctx *LeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitWrapped(ctx *WrappedContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitGe(ctx *GeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitExp(ctx *ExpContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitRoot(ctx *RootContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitLog(ctx *LogContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitSin(ctx *SinContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitCos(ctx *CosContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitTan(ctx *TanContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArcsin(ctx *ArcsinContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArccos(ctx *ArccosContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArctan(ctx *ArctanContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitSinh(ctx *SinhContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitCosh(ctx *CoshContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitTanh(ctx *TanhContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArcsinh(ctx *ArcsinhContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArccosh(ctx *ArccoshContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitArctanh(ctx *ArctanhContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseExpressionVisitor) VisitConstant(ctx *ConstantContext) interface{} {
	return v.VisitChildren(ctx)
}
