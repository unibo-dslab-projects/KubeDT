// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions // Expression
import "github.com/antlr4-go/antlr/v4"

// ExpressionListener is a complete listener for a parse tree produced by ExpressionParser.
type ExpressionListener interface {
	antlr.ParseTreeListener

	// EnterRule is called when entering the rule production.
	EnterRule(c *RuleContext)

	// EnterSub is called when entering the sub production.
	EnterSub(c *SubContext)

	// EnterOr is called when entering the or production.
	EnterOr(c *OrContext)

	// EnterConst is called when entering the const production.
	EnterConst(c *ConstContext)

	// EnterMul is called when entering the mul production.
	EnterMul(c *MulContext)

	// EnterVar is called when entering the var production.
	EnterVar(c *VarContext)

	// EnterFn is called when entering the fn production.
	EnterFn(c *FnContext)

	// EnterSum is called when entering the sum production.
	EnterSum(c *SumContext)

	// EnterLess is called when entering the less production.
	EnterLess(c *LessContext)

	// EnterEq is called when entering the eq production.
	EnterEq(c *EqContext)

	// EnterGreat is called when entering the great production.
	EnterGreat(c *GreatContext)

	// EnterDiv is called when entering the div production.
	EnterDiv(c *DivContext)

	// EnterNot is called when entering the not production.
	EnterNot(c *NotContext)

	// EnterImmediate is called when entering the immediate production.
	EnterImmediate(c *ImmediateContext)

	// EnterAnd is called when entering the and production.
	EnterAnd(c *AndContext)

	// EnterNe is called when entering the ne production.
	EnterNe(c *NeContext)

	// EnterLe is called when entering the le production.
	EnterLe(c *LeContext)

	// EnterWrapped is called when entering the wrapped production.
	EnterWrapped(c *WrappedContext)

	// EnterGe is called when entering the ge production.
	EnterGe(c *GeContext)

	// EnterExp is called when entering the exp production.
	EnterExp(c *ExpContext)

	// EnterRoot is called when entering the root production.
	EnterRoot(c *RootContext)

	// EnterLog is called when entering the log production.
	EnterLog(c *LogContext)

	// EnterSin is called when entering the sin production.
	EnterSin(c *SinContext)

	// EnterCos is called when entering the cos production.
	EnterCos(c *CosContext)

	// EnterTan is called when entering the tan production.
	EnterTan(c *TanContext)

	// EnterArcsin is called when entering the arcsin production.
	EnterArcsin(c *ArcsinContext)

	// EnterArccos is called when entering the arccos production.
	EnterArccos(c *ArccosContext)

	// EnterArctan is called when entering the arctan production.
	EnterArctan(c *ArctanContext)

	// EnterSinh is called when entering the sinh production.
	EnterSinh(c *SinhContext)

	// EnterCosh is called when entering the cosh production.
	EnterCosh(c *CoshContext)

	// EnterTanh is called when entering the tanh production.
	EnterTanh(c *TanhContext)

	// EnterArcsinh is called when entering the arcsinh production.
	EnterArcsinh(c *ArcsinhContext)

	// EnterArccosh is called when entering the arccosh production.
	EnterArccosh(c *ArccoshContext)

	// EnterArctanh is called when entering the arctanh production.
	EnterArctanh(c *ArctanhContext)

	// EnterConstant is called when entering the constant production.
	EnterConstant(c *ConstantContext)

	// ExitRule is called when exiting the rule production.
	ExitRule(c *RuleContext)

	// ExitSub is called when exiting the sub production.
	ExitSub(c *SubContext)

	// ExitOr is called when exiting the or production.
	ExitOr(c *OrContext)

	// ExitConst is called when exiting the const production.
	ExitConst(c *ConstContext)

	// ExitMul is called when exiting the mul production.
	ExitMul(c *MulContext)

	// ExitVar is called when exiting the var production.
	ExitVar(c *VarContext)

	// ExitFn is called when exiting the fn production.
	ExitFn(c *FnContext)

	// ExitSum is called when exiting the sum production.
	ExitSum(c *SumContext)

	// ExitLess is called when exiting the less production.
	ExitLess(c *LessContext)

	// ExitEq is called when exiting the eq production.
	ExitEq(c *EqContext)

	// ExitGreat is called when exiting the great production.
	ExitGreat(c *GreatContext)

	// ExitDiv is called when exiting the div production.
	ExitDiv(c *DivContext)

	// ExitNot is called when exiting the not production.
	ExitNot(c *NotContext)

	// ExitImmediate is called when exiting the immediate production.
	ExitImmediate(c *ImmediateContext)

	// ExitAnd is called when exiting the and production.
	ExitAnd(c *AndContext)

	// ExitNe is called when exiting the ne production.
	ExitNe(c *NeContext)

	// ExitLe is called when exiting the le production.
	ExitLe(c *LeContext)

	// ExitWrapped is called when exiting the wrapped production.
	ExitWrapped(c *WrappedContext)

	// ExitGe is called when exiting the ge production.
	ExitGe(c *GeContext)

	// ExitExp is called when exiting the exp production.
	ExitExp(c *ExpContext)

	// ExitRoot is called when exiting the root production.
	ExitRoot(c *RootContext)

	// ExitLog is called when exiting the log production.
	ExitLog(c *LogContext)

	// ExitSin is called when exiting the sin production.
	ExitSin(c *SinContext)

	// ExitCos is called when exiting the cos production.
	ExitCos(c *CosContext)

	// ExitTan is called when exiting the tan production.
	ExitTan(c *TanContext)

	// ExitArcsin is called when exiting the arcsin production.
	ExitArcsin(c *ArcsinContext)

	// ExitArccos is called when exiting the arccos production.
	ExitArccos(c *ArccosContext)

	// ExitArctan is called when exiting the arctan production.
	ExitArctan(c *ArctanContext)

	// ExitSinh is called when exiting the sinh production.
	ExitSinh(c *SinhContext)

	// ExitCosh is called when exiting the cosh production.
	ExitCosh(c *CoshContext)

	// ExitTanh is called when exiting the tanh production.
	ExitTanh(c *TanhContext)

	// ExitArcsinh is called when exiting the arcsinh production.
	ExitArcsinh(c *ArcsinhContext)

	// ExitArccosh is called when exiting the arccosh production.
	ExitArccosh(c *ArccoshContext)

	// ExitArctanh is called when exiting the arctanh production.
	ExitArctanh(c *ArctanhContext)

	// ExitConstant is called when exiting the constant production.
	ExitConstant(c *ConstantContext)
}
