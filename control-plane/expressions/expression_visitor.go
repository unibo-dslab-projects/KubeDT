// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions // Expression
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by ExpressionParser.
type ExpressionVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by ExpressionParser#rule.
	VisitRule(ctx *RuleContext) interface{}

	// Visit a parse tree produced by ExpressionParser#sub.
	VisitSub(ctx *SubContext) interface{}

	// Visit a parse tree produced by ExpressionParser#or.
	VisitOr(ctx *OrContext) interface{}

	// Visit a parse tree produced by ExpressionParser#const.
	VisitConst(ctx *ConstContext) interface{}

	// Visit a parse tree produced by ExpressionParser#mul.
	VisitMul(ctx *MulContext) interface{}

	// Visit a parse tree produced by ExpressionParser#var.
	VisitVar(ctx *VarContext) interface{}

	// Visit a parse tree produced by ExpressionParser#fn.
	VisitFn(ctx *FnContext) interface{}

	// Visit a parse tree produced by ExpressionParser#sum.
	VisitSum(ctx *SumContext) interface{}

	// Visit a parse tree produced by ExpressionParser#less.
	VisitLess(ctx *LessContext) interface{}

	// Visit a parse tree produced by ExpressionParser#eq.
	VisitEq(ctx *EqContext) interface{}

	// Visit a parse tree produced by ExpressionParser#great.
	VisitGreat(ctx *GreatContext) interface{}

	// Visit a parse tree produced by ExpressionParser#div.
	VisitDiv(ctx *DivContext) interface{}

	// Visit a parse tree produced by ExpressionParser#not.
	VisitNot(ctx *NotContext) interface{}

	// Visit a parse tree produced by ExpressionParser#immediate.
	VisitImmediate(ctx *ImmediateContext) interface{}

	// Visit a parse tree produced by ExpressionParser#and.
	VisitAnd(ctx *AndContext) interface{}

	// Visit a parse tree produced by ExpressionParser#ne.
	VisitNe(ctx *NeContext) interface{}

	// Visit a parse tree produced by ExpressionParser#le.
	VisitLe(ctx *LeContext) interface{}

	// Visit a parse tree produced by ExpressionParser#wrapped.
	VisitWrapped(ctx *WrappedContext) interface{}

	// Visit a parse tree produced by ExpressionParser#ge.
	VisitGe(ctx *GeContext) interface{}

	// Visit a parse tree produced by ExpressionParser#exp.
	VisitExp(ctx *ExpContext) interface{}

	// Visit a parse tree produced by ExpressionParser#root.
	VisitRoot(ctx *RootContext) interface{}

	// Visit a parse tree produced by ExpressionParser#log.
	VisitLog(ctx *LogContext) interface{}

	// Visit a parse tree produced by ExpressionParser#sin.
	VisitSin(ctx *SinContext) interface{}

	// Visit a parse tree produced by ExpressionParser#cos.
	VisitCos(ctx *CosContext) interface{}

	// Visit a parse tree produced by ExpressionParser#tan.
	VisitTan(ctx *TanContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arcsin.
	VisitArcsin(ctx *ArcsinContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arccos.
	VisitArccos(ctx *ArccosContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arctan.
	VisitArctan(ctx *ArctanContext) interface{}

	// Visit a parse tree produced by ExpressionParser#sinh.
	VisitSinh(ctx *SinhContext) interface{}

	// Visit a parse tree produced by ExpressionParser#cosh.
	VisitCosh(ctx *CoshContext) interface{}

	// Visit a parse tree produced by ExpressionParser#tanh.
	VisitTanh(ctx *TanhContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arcsinh.
	VisitArcsinh(ctx *ArcsinhContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arccosh.
	VisitArccosh(ctx *ArccoshContext) interface{}

	// Visit a parse tree produced by ExpressionParser#arctanh.
	VisitArctanh(ctx *ArctanhContext) interface{}

	// Visit a parse tree produced by ExpressionParser#constant.
	VisitConstant(ctx *ConstantContext) interface{}
}
