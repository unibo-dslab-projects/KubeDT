// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions // Expression
import "github.com/antlr4-go/antlr/v4"

// BaseExpressionListener is a complete listener for a parse tree produced by ExpressionParser.
type BaseExpressionListener struct{}

var _ ExpressionListener = &BaseExpressionListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseExpressionListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseExpressionListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseExpressionListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseExpressionListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterRule is called when production rule is entered.
func (s *BaseExpressionListener) EnterRule(ctx *RuleContext) {}

// ExitRule is called when production rule is exited.
func (s *BaseExpressionListener) ExitRule(ctx *RuleContext) {}

// EnterSub is called when production sub is entered.
func (s *BaseExpressionListener) EnterSub(ctx *SubContext) {}

// ExitSub is called when production sub is exited.
func (s *BaseExpressionListener) ExitSub(ctx *SubContext) {}

// EnterOr is called when production or is entered.
func (s *BaseExpressionListener) EnterOr(ctx *OrContext) {}

// ExitOr is called when production or is exited.
func (s *BaseExpressionListener) ExitOr(ctx *OrContext) {}

// EnterConst is called when production const is entered.
func (s *BaseExpressionListener) EnterConst(ctx *ConstContext) {}

// ExitConst is called when production const is exited.
func (s *BaseExpressionListener) ExitConst(ctx *ConstContext) {}

// EnterMul is called when production mul is entered.
func (s *BaseExpressionListener) EnterMul(ctx *MulContext) {}

// ExitMul is called when production mul is exited.
func (s *BaseExpressionListener) ExitMul(ctx *MulContext) {}

// EnterVar is called when production var is entered.
func (s *BaseExpressionListener) EnterVar(ctx *VarContext) {}

// ExitVar is called when production var is exited.
func (s *BaseExpressionListener) ExitVar(ctx *VarContext) {}

// EnterFn is called when production fn is entered.
func (s *BaseExpressionListener) EnterFn(ctx *FnContext) {}

// ExitFn is called when production fn is exited.
func (s *BaseExpressionListener) ExitFn(ctx *FnContext) {}

// EnterSum is called when production sum is entered.
func (s *BaseExpressionListener) EnterSum(ctx *SumContext) {}

// ExitSum is called when production sum is exited.
func (s *BaseExpressionListener) ExitSum(ctx *SumContext) {}

// EnterLess is called when production less is entered.
func (s *BaseExpressionListener) EnterLess(ctx *LessContext) {}

// ExitLess is called when production less is exited.
func (s *BaseExpressionListener) ExitLess(ctx *LessContext) {}

// EnterEq is called when production eq is entered.
func (s *BaseExpressionListener) EnterEq(ctx *EqContext) {}

// ExitEq is called when production eq is exited.
func (s *BaseExpressionListener) ExitEq(ctx *EqContext) {}

// EnterGreat is called when production great is entered.
func (s *BaseExpressionListener) EnterGreat(ctx *GreatContext) {}

// ExitGreat is called when production great is exited.
func (s *BaseExpressionListener) ExitGreat(ctx *GreatContext) {}

// EnterDiv is called when production div is entered.
func (s *BaseExpressionListener) EnterDiv(ctx *DivContext) {}

// ExitDiv is called when production div is exited.
func (s *BaseExpressionListener) ExitDiv(ctx *DivContext) {}

// EnterNot is called when production not is entered.
func (s *BaseExpressionListener) EnterNot(ctx *NotContext) {}

// ExitNot is called when production not is exited.
func (s *BaseExpressionListener) ExitNot(ctx *NotContext) {}

// EnterImmediate is called when production immediate is entered.
func (s *BaseExpressionListener) EnterImmediate(ctx *ImmediateContext) {}

// ExitImmediate is called when production immediate is exited.
func (s *BaseExpressionListener) ExitImmediate(ctx *ImmediateContext) {}

// EnterAnd is called when production and is entered.
func (s *BaseExpressionListener) EnterAnd(ctx *AndContext) {}

// ExitAnd is called when production and is exited.
func (s *BaseExpressionListener) ExitAnd(ctx *AndContext) {}

// EnterNe is called when production ne is entered.
func (s *BaseExpressionListener) EnterNe(ctx *NeContext) {}

// ExitNe is called when production ne is exited.
func (s *BaseExpressionListener) ExitNe(ctx *NeContext) {}

// EnterLe is called when production le is entered.
func (s *BaseExpressionListener) EnterLe(ctx *LeContext) {}

// ExitLe is called when production le is exited.
func (s *BaseExpressionListener) ExitLe(ctx *LeContext) {}

// EnterWrapped is called when production wrapped is entered.
func (s *BaseExpressionListener) EnterWrapped(ctx *WrappedContext) {}

// ExitWrapped is called when production wrapped is exited.
func (s *BaseExpressionListener) ExitWrapped(ctx *WrappedContext) {}

// EnterGe is called when production ge is entered.
func (s *BaseExpressionListener) EnterGe(ctx *GeContext) {}

// ExitGe is called when production ge is exited.
func (s *BaseExpressionListener) ExitGe(ctx *GeContext) {}

// EnterExp is called when production exp is entered.
func (s *BaseExpressionListener) EnterExp(ctx *ExpContext) {}

// ExitExp is called when production exp is exited.
func (s *BaseExpressionListener) ExitExp(ctx *ExpContext) {}

// EnterRoot is called when production root is entered.
func (s *BaseExpressionListener) EnterRoot(ctx *RootContext) {}

// ExitRoot is called when production root is exited.
func (s *BaseExpressionListener) ExitRoot(ctx *RootContext) {}

// EnterLog is called when production log is entered.
func (s *BaseExpressionListener) EnterLog(ctx *LogContext) {}

// ExitLog is called when production log is exited.
func (s *BaseExpressionListener) ExitLog(ctx *LogContext) {}

// EnterSin is called when production sin is entered.
func (s *BaseExpressionListener) EnterSin(ctx *SinContext) {}

// ExitSin is called when production sin is exited.
func (s *BaseExpressionListener) ExitSin(ctx *SinContext) {}

// EnterCos is called when production cos is entered.
func (s *BaseExpressionListener) EnterCos(ctx *CosContext) {}

// ExitCos is called when production cos is exited.
func (s *BaseExpressionListener) ExitCos(ctx *CosContext) {}

// EnterTan is called when production tan is entered.
func (s *BaseExpressionListener) EnterTan(ctx *TanContext) {}

// ExitTan is called when production tan is exited.
func (s *BaseExpressionListener) ExitTan(ctx *TanContext) {}

// EnterArcsin is called when production arcsin is entered.
func (s *BaseExpressionListener) EnterArcsin(ctx *ArcsinContext) {}

// ExitArcsin is called when production arcsin is exited.
func (s *BaseExpressionListener) ExitArcsin(ctx *ArcsinContext) {}

// EnterArccos is called when production arccos is entered.
func (s *BaseExpressionListener) EnterArccos(ctx *ArccosContext) {}

// ExitArccos is called when production arccos is exited.
func (s *BaseExpressionListener) ExitArccos(ctx *ArccosContext) {}

// EnterArctan is called when production arctan is entered.
func (s *BaseExpressionListener) EnterArctan(ctx *ArctanContext) {}

// ExitArctan is called when production arctan is exited.
func (s *BaseExpressionListener) ExitArctan(ctx *ArctanContext) {}

// EnterSinh is called when production sinh is entered.
func (s *BaseExpressionListener) EnterSinh(ctx *SinhContext) {}

// ExitSinh is called when production sinh is exited.
func (s *BaseExpressionListener) ExitSinh(ctx *SinhContext) {}

// EnterCosh is called when production cosh is entered.
func (s *BaseExpressionListener) EnterCosh(ctx *CoshContext) {}

// ExitCosh is called when production cosh is exited.
func (s *BaseExpressionListener) ExitCosh(ctx *CoshContext) {}

// EnterTanh is called when production tanh is entered.
func (s *BaseExpressionListener) EnterTanh(ctx *TanhContext) {}

// ExitTanh is called when production tanh is exited.
func (s *BaseExpressionListener) ExitTanh(ctx *TanhContext) {}

// EnterArcsinh is called when production arcsinh is entered.
func (s *BaseExpressionListener) EnterArcsinh(ctx *ArcsinhContext) {}

// ExitArcsinh is called when production arcsinh is exited.
func (s *BaseExpressionListener) ExitArcsinh(ctx *ArcsinhContext) {}

// EnterArccosh is called when production arccosh is entered.
func (s *BaseExpressionListener) EnterArccosh(ctx *ArccoshContext) {}

// ExitArccosh is called when production arccosh is exited.
func (s *BaseExpressionListener) ExitArccosh(ctx *ArccoshContext) {}

// EnterArctanh is called when production arctanh is entered.
func (s *BaseExpressionListener) EnterArctanh(ctx *ArctanhContext) {}

// ExitArctanh is called when production arctanh is exited.
func (s *BaseExpressionListener) ExitArctanh(ctx *ArctanhContext) {}

// EnterConstant is called when production constant is entered.
func (s *BaseExpressionListener) EnterConstant(ctx *ConstantContext) {}

// ExitConstant is called when production constant is exited.
func (s *BaseExpressionListener) ExitConstant(ctx *ConstantContext) {}
