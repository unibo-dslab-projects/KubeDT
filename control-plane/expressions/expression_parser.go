// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions // Expression
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type ExpressionParser struct {
	*antlr.BaseParser
}

var ExpressionParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func expressionParserInit() {
	staticData := &ExpressionParserStaticData
	staticData.LiteralNames = []string{
		"", "", "','", "'('", "')'", "", "", "'+'", "'-'", "'*'", "'/'", "'>'",
		"'<'", "'>='", "'<='", "'=='", "'!='", "'&&'", "'||'", "'!'", "'{{'",
		"'}}'", "'pow'", "'root'", "'log'", "'fact'", "'sin'", "'cos'", "'tan'",
		"'arcsin'", "'arccos'", "'arctan'", "'sinh'", "'cosh'", "'tanh'", "'arcsinh'",
		"'arccosh'", "'arctanh'", "'pi'", "'e'",
	}
	staticData.SymbolicNames = []string{
		"", "WHITESP", "COMMA", "LPAR", "RPAR", "NUMBER", "DECIMAL", "PLUS",
		"MINUS", "TIMES", "DIV", "GREAT", "LESS", "GE", "LE", "EQ", "NE", "AND",
		"OR", "NOT", "VARSTART", "VAREND", "POW", "ROOT", "LOG", "FACT", "SIN",
		"COS", "TAN", "ARCSIN", "ARCCOS", "ARCTAN", "SINH", "COSH", "TANH",
		"ARCSINH", "ARCCOSH", "ARCTANH", "PI", "E", "VAR",
	}
	staticData.RuleNames = []string{
		"rule", "expression", "function", "constant",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 40, 156, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 1, 0, 1,
		0, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 19, 8, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 28, 8, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 5, 1, 66, 8, 1, 10,
		1, 12, 1, 69, 9, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1,
		2, 3, 2, 152, 8, 2, 1, 3, 1, 3, 1, 3, 0, 1, 2, 4, 0, 2, 4, 6, 0, 2, 1,
		0, 5, 6, 1, 0, 38, 39, 183, 0, 8, 1, 0, 0, 0, 2, 27, 1, 0, 0, 0, 4, 151,
		1, 0, 0, 0, 6, 153, 1, 0, 0, 0, 8, 9, 3, 2, 1, 0, 9, 10, 5, 0, 0, 1, 10,
		1, 1, 0, 0, 0, 11, 12, 6, 1, -1, 0, 12, 28, 3, 4, 2, 0, 13, 14, 5, 3, 0,
		0, 14, 15, 3, 2, 1, 0, 15, 16, 5, 4, 0, 0, 16, 28, 1, 0, 0, 0, 17, 19,
		5, 8, 0, 0, 18, 17, 1, 0, 0, 0, 18, 19, 1, 0, 0, 0, 19, 20, 1, 0, 0, 0,
		20, 28, 7, 0, 0, 0, 21, 22, 5, 19, 0, 0, 22, 28, 3, 2, 1, 3, 23, 24, 5,
		20, 0, 0, 24, 25, 5, 40, 0, 0, 25, 28, 5, 21, 0, 0, 26, 28, 3, 6, 3, 0,
		27, 11, 1, 0, 0, 0, 27, 13, 1, 0, 0, 0, 27, 18, 1, 0, 0, 0, 27, 21, 1,
		0, 0, 0, 27, 23, 1, 0, 0, 0, 27, 26, 1, 0, 0, 0, 28, 67, 1, 0, 0, 0, 29,
		30, 10, 15, 0, 0, 30, 31, 5, 9, 0, 0, 31, 66, 3, 2, 1, 16, 32, 33, 10,
		14, 0, 0, 33, 34, 5, 10, 0, 0, 34, 66, 3, 2, 1, 15, 35, 36, 10, 13, 0,
		0, 36, 37, 5, 7, 0, 0, 37, 66, 3, 2, 1, 14, 38, 39, 10, 12, 0, 0, 39, 40,
		5, 8, 0, 0, 40, 66, 3, 2, 1, 13, 41, 42, 10, 11, 0, 0, 42, 43, 5, 11, 0,
		0, 43, 66, 3, 2, 1, 12, 44, 45, 10, 10, 0, 0, 45, 46, 5, 12, 0, 0, 46,
		66, 3, 2, 1, 11, 47, 48, 10, 9, 0, 0, 48, 49, 5, 13, 0, 0, 49, 66, 3, 2,
		1, 10, 50, 51, 10, 8, 0, 0, 51, 52, 5, 14, 0, 0, 52, 66, 3, 2, 1, 9, 53,
		54, 10, 7, 0, 0, 54, 55, 5, 15, 0, 0, 55, 66, 3, 2, 1, 8, 56, 57, 10, 6,
		0, 0, 57, 58, 5, 16, 0, 0, 58, 66, 3, 2, 1, 7, 59, 60, 10, 5, 0, 0, 60,
		61, 5, 17, 0, 0, 61, 66, 3, 2, 1, 6, 62, 63, 10, 4, 0, 0, 63, 64, 5, 18,
		0, 0, 64, 66, 3, 2, 1, 5, 65, 29, 1, 0, 0, 0, 65, 32, 1, 0, 0, 0, 65, 35,
		1, 0, 0, 0, 65, 38, 1, 0, 0, 0, 65, 41, 1, 0, 0, 0, 65, 44, 1, 0, 0, 0,
		65, 47, 1, 0, 0, 0, 65, 50, 1, 0, 0, 0, 65, 53, 1, 0, 0, 0, 65, 56, 1,
		0, 0, 0, 65, 59, 1, 0, 0, 0, 65, 62, 1, 0, 0, 0, 66, 69, 1, 0, 0, 0, 67,
		65, 1, 0, 0, 0, 67, 68, 1, 0, 0, 0, 68, 3, 1, 0, 0, 0, 69, 67, 1, 0, 0,
		0, 70, 71, 5, 22, 0, 0, 71, 72, 5, 3, 0, 0, 72, 73, 3, 2, 1, 0, 73, 74,
		5, 2, 0, 0, 74, 75, 3, 2, 1, 0, 75, 76, 5, 4, 0, 0, 76, 152, 1, 0, 0, 0,
		77, 78, 5, 23, 0, 0, 78, 79, 5, 3, 0, 0, 79, 80, 3, 2, 1, 0, 80, 81, 5,
		2, 0, 0, 81, 82, 3, 2, 1, 0, 82, 83, 5, 4, 0, 0, 83, 152, 1, 0, 0, 0, 84,
		85, 5, 24, 0, 0, 85, 86, 5, 3, 0, 0, 86, 87, 3, 2, 1, 0, 87, 88, 5, 2,
		0, 0, 88, 89, 3, 2, 1, 0, 89, 90, 5, 4, 0, 0, 90, 152, 1, 0, 0, 0, 91,
		92, 5, 26, 0, 0, 92, 93, 5, 3, 0, 0, 93, 94, 3, 2, 1, 0, 94, 95, 5, 4,
		0, 0, 95, 152, 1, 0, 0, 0, 96, 97, 5, 27, 0, 0, 97, 98, 5, 3, 0, 0, 98,
		99, 3, 2, 1, 0, 99, 100, 5, 4, 0, 0, 100, 152, 1, 0, 0, 0, 101, 102, 5,
		28, 0, 0, 102, 103, 5, 3, 0, 0, 103, 104, 3, 2, 1, 0, 104, 105, 5, 4, 0,
		0, 105, 152, 1, 0, 0, 0, 106, 107, 5, 29, 0, 0, 107, 108, 5, 3, 0, 0, 108,
		109, 3, 2, 1, 0, 109, 110, 5, 4, 0, 0, 110, 152, 1, 0, 0, 0, 111, 112,
		5, 30, 0, 0, 112, 113, 5, 3, 0, 0, 113, 114, 3, 2, 1, 0, 114, 115, 5, 4,
		0, 0, 115, 152, 1, 0, 0, 0, 116, 117, 5, 31, 0, 0, 117, 118, 5, 3, 0, 0,
		118, 119, 3, 2, 1, 0, 119, 120, 5, 4, 0, 0, 120, 152, 1, 0, 0, 0, 121,
		122, 5, 32, 0, 0, 122, 123, 5, 3, 0, 0, 123, 124, 3, 2, 1, 0, 124, 125,
		5, 4, 0, 0, 125, 152, 1, 0, 0, 0, 126, 127, 5, 33, 0, 0, 127, 128, 5, 3,
		0, 0, 128, 129, 3, 2, 1, 0, 129, 130, 5, 4, 0, 0, 130, 152, 1, 0, 0, 0,
		131, 132, 5, 34, 0, 0, 132, 133, 5, 3, 0, 0, 133, 134, 3, 2, 1, 0, 134,
		135, 5, 4, 0, 0, 135, 152, 1, 0, 0, 0, 136, 137, 5, 35, 0, 0, 137, 138,
		5, 3, 0, 0, 138, 139, 3, 2, 1, 0, 139, 140, 5, 4, 0, 0, 140, 152, 1, 0,
		0, 0, 141, 142, 5, 36, 0, 0, 142, 143, 5, 3, 0, 0, 143, 144, 3, 2, 1, 0,
		144, 145, 5, 4, 0, 0, 145, 152, 1, 0, 0, 0, 146, 147, 5, 37, 0, 0, 147,
		148, 5, 3, 0, 0, 148, 149, 3, 2, 1, 0, 149, 150, 5, 4, 0, 0, 150, 152,
		1, 0, 0, 0, 151, 70, 1, 0, 0, 0, 151, 77, 1, 0, 0, 0, 151, 84, 1, 0, 0,
		0, 151, 91, 1, 0, 0, 0, 151, 96, 1, 0, 0, 0, 151, 101, 1, 0, 0, 0, 151,
		106, 1, 0, 0, 0, 151, 111, 1, 0, 0, 0, 151, 116, 1, 0, 0, 0, 151, 121,
		1, 0, 0, 0, 151, 126, 1, 0, 0, 0, 151, 131, 1, 0, 0, 0, 151, 136, 1, 0,
		0, 0, 151, 141, 1, 0, 0, 0, 151, 146, 1, 0, 0, 0, 152, 5, 1, 0, 0, 0, 153,
		154, 7, 1, 0, 0, 154, 7, 1, 0, 0, 0, 5, 18, 27, 65, 67, 151,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// ExpressionParserInit initializes any static state used to implement ExpressionParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewExpressionParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func ExpressionParserInit() {
	staticData := &ExpressionParserStaticData
	staticData.once.Do(expressionParserInit)
}

// NewExpressionParser produces a new parser instance for the optional input antlr.TokenStream.
func NewExpressionParser(input antlr.TokenStream) *ExpressionParser {
	ExpressionParserInit()
	this := new(ExpressionParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &ExpressionParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "Expression.g4"

	return this
}

// ExpressionParser tokens.
const (
	ExpressionParserEOF      = antlr.TokenEOF
	ExpressionParserWHITESP  = 1
	ExpressionParserCOMMA    = 2
	ExpressionParserLPAR     = 3
	ExpressionParserRPAR     = 4
	ExpressionParserNUMBER   = 5
	ExpressionParserDECIMAL  = 6
	ExpressionParserPLUS     = 7
	ExpressionParserMINUS    = 8
	ExpressionParserTIMES    = 9
	ExpressionParserDIV      = 10
	ExpressionParserGREAT    = 11
	ExpressionParserLESS     = 12
	ExpressionParserGE       = 13
	ExpressionParserLE       = 14
	ExpressionParserEQ       = 15
	ExpressionParserNE       = 16
	ExpressionParserAND      = 17
	ExpressionParserOR       = 18
	ExpressionParserNOT      = 19
	ExpressionParserVARSTART = 20
	ExpressionParserVAREND   = 21
	ExpressionParserPOW      = 22
	ExpressionParserROOT     = 23
	ExpressionParserLOG      = 24
	ExpressionParserFACT     = 25
	ExpressionParserSIN      = 26
	ExpressionParserCOS      = 27
	ExpressionParserTAN      = 28
	ExpressionParserARCSIN   = 29
	ExpressionParserARCCOS   = 30
	ExpressionParserARCTAN   = 31
	ExpressionParserSINH     = 32
	ExpressionParserCOSH     = 33
	ExpressionParserTANH     = 34
	ExpressionParserARCSINH  = 35
	ExpressionParserARCCOSH  = 36
	ExpressionParserARCTANH  = 37
	ExpressionParserPI       = 38
	ExpressionParserE        = 39
	ExpressionParserVAR      = 40
)

// ExpressionParser rules.
const (
	ExpressionParserRULE_rule       = 0
	ExpressionParserRULE_expression = 1
	ExpressionParserRULE_function   = 2
	ExpressionParserRULE_constant   = 3
)

// IRuleContext is an interface to support dynamic dispatch.
type IRuleContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	Expression() IExpressionContext
	EOF() antlr.TerminalNode

	// IsRuleContext differentiates from other interfaces.
	IsRuleContext()
}

type RuleContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyRuleContext() *RuleContext {
	var p = new(RuleContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_rule
	return p
}

func InitEmptyRuleContext(p *RuleContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_rule
}

func (*RuleContext) IsRuleContext() {}

func NewRuleContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RuleContext {
	var p = new(RuleContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ExpressionParserRULE_rule

	return p
}

func (s *RuleContext) GetParser() antlr.Parser { return s.parser }

func (s *RuleContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *RuleContext) EOF() antlr.TerminalNode {
	return s.GetToken(ExpressionParserEOF, 0)
}

func (s *RuleContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RuleContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RuleContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterRule(s)
	}
}

func (s *RuleContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitRule(s)
	}
}

func (s *RuleContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitRule(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ExpressionParser) Rule_() (localctx IRuleContext) {
	localctx = NewRuleContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, ExpressionParserRULE_rule)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(8)
		p.expression(0)
	}
	{
		p.SetState(9)
		p.Match(ExpressionParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext {
	var p = new(ExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_expression
	return p
}

func InitEmptyExpressionContext(p *ExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_expression
}

func (*ExpressionContext) IsExpressionContext() {}

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	var p = new(ExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ExpressionParserRULE_expression

	return p
}

func (s *ExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionContext) CopyAll(ctx *ExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type SubContext struct {
	ExpressionContext
}

func NewSubContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SubContext {
	var p = new(SubContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *SubContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *SubContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SubContext) MINUS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserMINUS, 0)
}

func (s *SubContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterSub(s)
	}
}

func (s *SubContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitSub(s)
	}
}

func (s *SubContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitSub(s)

	default:
		return t.VisitChildren(s)
	}
}

type OrContext struct {
	ExpressionContext
}

func NewOrContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OrContext {
	var p = new(OrContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *OrContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OrContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *OrContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *OrContext) OR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserOR, 0)
}

func (s *OrContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterOr(s)
	}
}

func (s *OrContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitOr(s)
	}
}

func (s *OrContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitOr(s)

	default:
		return t.VisitChildren(s)
	}
}

type ConstContext struct {
	ExpressionContext
}

func NewConstContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ConstContext {
	var p = new(ConstContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ConstContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConstContext) Constant() IConstantContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConstantContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConstantContext)
}

func (s *ConstContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterConst(s)
	}
}

func (s *ConstContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitConst(s)
	}
}

func (s *ConstContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitConst(s)

	default:
		return t.VisitChildren(s)
	}
}

type MulContext struct {
	ExpressionContext
}

func NewMulContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MulContext {
	var p = new(MulContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *MulContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MulContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *MulContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *MulContext) TIMES() antlr.TerminalNode {
	return s.GetToken(ExpressionParserTIMES, 0)
}

func (s *MulContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterMul(s)
	}
}

func (s *MulContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitMul(s)
	}
}

func (s *MulContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitMul(s)

	default:
		return t.VisitChildren(s)
	}
}

type VarContext struct {
	ExpressionContext
}

func NewVarContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VarContext {
	var p = new(VarContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *VarContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VarContext) VARSTART() antlr.TerminalNode {
	return s.GetToken(ExpressionParserVARSTART, 0)
}

func (s *VarContext) VAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserVAR, 0)
}

func (s *VarContext) VAREND() antlr.TerminalNode {
	return s.GetToken(ExpressionParserVAREND, 0)
}

func (s *VarContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterVar(s)
	}
}

func (s *VarContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitVar(s)
	}
}

func (s *VarContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitVar(s)

	default:
		return t.VisitChildren(s)
	}
}

type FnContext struct {
	ExpressionContext
}

func NewFnContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FnContext {
	var p = new(FnContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *FnContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FnContext) Function() IFunctionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFunctionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFunctionContext)
}

func (s *FnContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterFn(s)
	}
}

func (s *FnContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitFn(s)
	}
}

func (s *FnContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitFn(s)

	default:
		return t.VisitChildren(s)
	}
}

type SumContext struct {
	ExpressionContext
}

func NewSumContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SumContext {
	var p = new(SumContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *SumContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SumContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *SumContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SumContext) PLUS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserPLUS, 0)
}

func (s *SumContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterSum(s)
	}
}

func (s *SumContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitSum(s)
	}
}

func (s *SumContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitSum(s)

	default:
		return t.VisitChildren(s)
	}
}

type LessContext struct {
	ExpressionContext
}

func NewLessContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LessContext {
	var p = new(LessContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *LessContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LessContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LessContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LessContext) LESS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLESS, 0)
}

func (s *LessContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterLess(s)
	}
}

func (s *LessContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitLess(s)
	}
}

func (s *LessContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitLess(s)

	default:
		return t.VisitChildren(s)
	}
}

type EqContext struct {
	ExpressionContext
}

func NewEqContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *EqContext {
	var p = new(EqContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *EqContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EqContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *EqContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *EqContext) EQ() antlr.TerminalNode {
	return s.GetToken(ExpressionParserEQ, 0)
}

func (s *EqContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterEq(s)
	}
}

func (s *EqContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitEq(s)
	}
}

func (s *EqContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitEq(s)

	default:
		return t.VisitChildren(s)
	}
}

type GreatContext struct {
	ExpressionContext
}

func NewGreatContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *GreatContext {
	var p = new(GreatContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *GreatContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *GreatContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *GreatContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *GreatContext) GREAT() antlr.TerminalNode {
	return s.GetToken(ExpressionParserGREAT, 0)
}

func (s *GreatContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterGreat(s)
	}
}

func (s *GreatContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitGreat(s)
	}
}

func (s *GreatContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitGreat(s)

	default:
		return t.VisitChildren(s)
	}
}

type DivContext struct {
	ExpressionContext
}

func NewDivContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DivContext {
	var p = new(DivContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *DivContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DivContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *DivContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *DivContext) DIV() antlr.TerminalNode {
	return s.GetToken(ExpressionParserDIV, 0)
}

func (s *DivContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterDiv(s)
	}
}

func (s *DivContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitDiv(s)
	}
}

func (s *DivContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitDiv(s)

	default:
		return t.VisitChildren(s)
	}
}

type NotContext struct {
	ExpressionContext
}

func NewNotContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NotContext {
	var p = new(NotContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *NotContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NotContext) NOT() antlr.TerminalNode {
	return s.GetToken(ExpressionParserNOT, 0)
}

func (s *NotContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *NotContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterNot(s)
	}
}

func (s *NotContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitNot(s)
	}
}

func (s *NotContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitNot(s)

	default:
		return t.VisitChildren(s)
	}
}

type ImmediateContext struct {
	ExpressionContext
}

func NewImmediateContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ImmediateContext {
	var p = new(ImmediateContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ImmediateContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ImmediateContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(ExpressionParserNUMBER, 0)
}

func (s *ImmediateContext) DECIMAL() antlr.TerminalNode {
	return s.GetToken(ExpressionParserDECIMAL, 0)
}

func (s *ImmediateContext) MINUS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserMINUS, 0)
}

func (s *ImmediateContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterImmediate(s)
	}
}

func (s *ImmediateContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitImmediate(s)
	}
}

func (s *ImmediateContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitImmediate(s)

	default:
		return t.VisitChildren(s)
	}
}

type AndContext struct {
	ExpressionContext
}

func NewAndContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AndContext {
	var p = new(AndContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *AndContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AndContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AndContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *AndContext) AND() antlr.TerminalNode {
	return s.GetToken(ExpressionParserAND, 0)
}

func (s *AndContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterAnd(s)
	}
}

func (s *AndContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitAnd(s)
	}
}

func (s *AndContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitAnd(s)

	default:
		return t.VisitChildren(s)
	}
}

type NeContext struct {
	ExpressionContext
}

func NewNeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NeContext {
	var p = new(NeContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *NeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NeContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *NeContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *NeContext) NE() antlr.TerminalNode {
	return s.GetToken(ExpressionParserNE, 0)
}

func (s *NeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterNe(s)
	}
}

func (s *NeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitNe(s)
	}
}

func (s *NeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitNe(s)

	default:
		return t.VisitChildren(s)
	}
}

type LeContext struct {
	ExpressionContext
}

func NewLeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LeContext {
	var p = new(LeContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *LeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LeContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LeContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LeContext) LE() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLE, 0)
}

func (s *LeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterLe(s)
	}
}

func (s *LeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitLe(s)
	}
}

func (s *LeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitLe(s)

	default:
		return t.VisitChildren(s)
	}
}

type WrappedContext struct {
	ExpressionContext
}

func NewWrappedContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *WrappedContext {
	var p = new(WrappedContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *WrappedContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *WrappedContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *WrappedContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *WrappedContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *WrappedContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterWrapped(s)
	}
}

func (s *WrappedContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitWrapped(s)
	}
}

func (s *WrappedContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitWrapped(s)

	default:
		return t.VisitChildren(s)
	}
}

type GeContext struct {
	ExpressionContext
}

func NewGeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *GeContext {
	var p = new(GeContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *GeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *GeContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *GeContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *GeContext) GE() antlr.TerminalNode {
	return s.GetToken(ExpressionParserGE, 0)
}

func (s *GeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterGe(s)
	}
}

func (s *GeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitGe(s)
	}
}

func (s *GeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitGe(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ExpressionParser) Expression() (localctx IExpressionContext) {
	return p.expression(0)
}

func (p *ExpressionParser) expression(_p int) (localctx IExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 2
	p.EnterRecursionRule(localctx, 2, ExpressionParserRULE_expression, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(27)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case ExpressionParserPOW, ExpressionParserROOT, ExpressionParserLOG, ExpressionParserSIN, ExpressionParserCOS, ExpressionParserTAN, ExpressionParserARCSIN, ExpressionParserARCCOS, ExpressionParserARCTAN, ExpressionParserSINH, ExpressionParserCOSH, ExpressionParserTANH, ExpressionParserARCSINH, ExpressionParserARCCOSH, ExpressionParserARCTANH:
		localctx = NewFnContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(12)
			p.Function()
		}

	case ExpressionParserLPAR:
		localctx = NewWrappedContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(13)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(14)
			p.expression(0)
		}
		{
			p.SetState(15)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserNUMBER, ExpressionParserDECIMAL, ExpressionParserMINUS:
		localctx = NewImmediateContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		p.SetState(18)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == ExpressionParserMINUS {
			{
				p.SetState(17)
				p.Match(ExpressionParserMINUS)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}
		{
			p.SetState(20)
			_la = p.GetTokenStream().LA(1)

			if !(_la == ExpressionParserNUMBER || _la == ExpressionParserDECIMAL) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	case ExpressionParserNOT:
		localctx = NewNotContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(21)
			p.Match(ExpressionParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(22)
			p.expression(3)
		}

	case ExpressionParserVARSTART:
		localctx = NewVarContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(23)
			p.Match(ExpressionParserVARSTART)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(24)
			p.Match(ExpressionParserVAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(25)
			p.Match(ExpressionParserVAREND)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserPI, ExpressionParserE:
		localctx = NewConstContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(26)
			p.Constant()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(67)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(65)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 2, p.GetParserRuleContext()) {
			case 1:
				localctx = NewMulContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(29)

				if !(p.Precpred(p.GetParserRuleContext(), 15)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 15)", ""))
					goto errorExit
				}
				{
					p.SetState(30)
					p.Match(ExpressionParserTIMES)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(31)
					p.expression(16)
				}

			case 2:
				localctx = NewDivContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(32)

				if !(p.Precpred(p.GetParserRuleContext(), 14)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 14)", ""))
					goto errorExit
				}
				{
					p.SetState(33)
					p.Match(ExpressionParserDIV)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(34)
					p.expression(15)
				}

			case 3:
				localctx = NewSumContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(35)

				if !(p.Precpred(p.GetParserRuleContext(), 13)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 13)", ""))
					goto errorExit
				}
				{
					p.SetState(36)
					p.Match(ExpressionParserPLUS)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(37)
					p.expression(14)
				}

			case 4:
				localctx = NewSubContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(38)

				if !(p.Precpred(p.GetParserRuleContext(), 12)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 12)", ""))
					goto errorExit
				}
				{
					p.SetState(39)
					p.Match(ExpressionParserMINUS)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(40)
					p.expression(13)
				}

			case 5:
				localctx = NewGreatContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(41)

				if !(p.Precpred(p.GetParserRuleContext(), 11)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 11)", ""))
					goto errorExit
				}
				{
					p.SetState(42)
					p.Match(ExpressionParserGREAT)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(43)
					p.expression(12)
				}

			case 6:
				localctx = NewLessContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(44)

				if !(p.Precpred(p.GetParserRuleContext(), 10)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 10)", ""))
					goto errorExit
				}
				{
					p.SetState(45)
					p.Match(ExpressionParserLESS)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(46)
					p.expression(11)
				}

			case 7:
				localctx = NewGeContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(47)

				if !(p.Precpred(p.GetParserRuleContext(), 9)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 9)", ""))
					goto errorExit
				}
				{
					p.SetState(48)
					p.Match(ExpressionParserGE)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(49)
					p.expression(10)
				}

			case 8:
				localctx = NewLeContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(50)

				if !(p.Precpred(p.GetParserRuleContext(), 8)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 8)", ""))
					goto errorExit
				}
				{
					p.SetState(51)
					p.Match(ExpressionParserLE)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(52)
					p.expression(9)
				}

			case 9:
				localctx = NewEqContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(53)

				if !(p.Precpred(p.GetParserRuleContext(), 7)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 7)", ""))
					goto errorExit
				}
				{
					p.SetState(54)
					p.Match(ExpressionParserEQ)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(55)
					p.expression(8)
				}

			case 10:
				localctx = NewNeContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(56)

				if !(p.Precpred(p.GetParserRuleContext(), 6)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 6)", ""))
					goto errorExit
				}
				{
					p.SetState(57)
					p.Match(ExpressionParserNE)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(58)
					p.expression(7)
				}

			case 11:
				localctx = NewAndContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(59)

				if !(p.Precpred(p.GetParserRuleContext(), 5)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 5)", ""))
					goto errorExit
				}
				{
					p.SetState(60)
					p.Match(ExpressionParserAND)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(61)
					p.expression(6)
				}

			case 12:
				localctx = NewOrContext(p, NewExpressionContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, ExpressionParserRULE_expression)
				p.SetState(62)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(63)
					p.Match(ExpressionParserOR)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(64)
					p.expression(5)
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(69)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFunctionContext is an interface to support dynamic dispatch.
type IFunctionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsFunctionContext differentiates from other interfaces.
	IsFunctionContext()
}

type FunctionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFunctionContext() *FunctionContext {
	var p = new(FunctionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_function
	return p
}

func InitEmptyFunctionContext(p *FunctionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_function
}

func (*FunctionContext) IsFunctionContext() {}

func NewFunctionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FunctionContext {
	var p = new(FunctionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ExpressionParserRULE_function

	return p
}

func (s *FunctionContext) GetParser() antlr.Parser { return s.parser }

func (s *FunctionContext) CopyAll(ctx *FunctionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *FunctionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type TanContext struct {
	FunctionContext
}

func NewTanContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TanContext {
	var p = new(TanContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *TanContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TanContext) TAN() antlr.TerminalNode {
	return s.GetToken(ExpressionParserTAN, 0)
}

func (s *TanContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *TanContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *TanContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *TanContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterTan(s)
	}
}

func (s *TanContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitTan(s)
	}
}

func (s *TanContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitTan(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogContext struct {
	FunctionContext
}

func NewLogContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogContext {
	var p = new(LogContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *LogContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogContext) LOG() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLOG, 0)
}

func (s *LogContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *LogContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LogContext) COMMA() antlr.TerminalNode {
	return s.GetToken(ExpressionParserCOMMA, 0)
}

func (s *LogContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *LogContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterLog(s)
	}
}

func (s *LogContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitLog(s)
	}
}

func (s *LogContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitLog(s)

	default:
		return t.VisitChildren(s)
	}
}

type SinhContext struct {
	FunctionContext
}

func NewSinhContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SinhContext {
	var p = new(SinhContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *SinhContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SinhContext) SINH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserSINH, 0)
}

func (s *SinhContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *SinhContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SinhContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *SinhContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterSinh(s)
	}
}

func (s *SinhContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitSinh(s)
	}
}

func (s *SinhContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitSinh(s)

	default:
		return t.VisitChildren(s)
	}
}

type CosContext struct {
	FunctionContext
}

func NewCosContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *CosContext {
	var p = new(CosContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *CosContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CosContext) COS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserCOS, 0)
}

func (s *CosContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *CosContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CosContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *CosContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterCos(s)
	}
}

func (s *CosContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitCos(s)
	}
}

func (s *CosContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitCos(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArccosContext struct {
	FunctionContext
}

func NewArccosContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArccosContext {
	var p = new(ArccosContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArccosContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArccosContext) ARCCOS() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCCOS, 0)
}

func (s *ArccosContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArccosContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArccosContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArccosContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArccos(s)
	}
}

func (s *ArccosContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArccos(s)
	}
}

func (s *ArccosContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArccos(s)

	default:
		return t.VisitChildren(s)
	}
}

type CoshContext struct {
	FunctionContext
}

func NewCoshContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *CoshContext {
	var p = new(CoshContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *CoshContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CoshContext) COSH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserCOSH, 0)
}

func (s *CoshContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *CoshContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *CoshContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *CoshContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterCosh(s)
	}
}

func (s *CoshContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitCosh(s)
	}
}

func (s *CoshContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitCosh(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArcsinhContext struct {
	FunctionContext
}

func NewArcsinhContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArcsinhContext {
	var p = new(ArcsinhContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArcsinhContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArcsinhContext) ARCSINH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCSINH, 0)
}

func (s *ArcsinhContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArcsinhContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArcsinhContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArcsinhContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArcsinh(s)
	}
}

func (s *ArcsinhContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArcsinh(s)
	}
}

func (s *ArcsinhContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArcsinh(s)

	default:
		return t.VisitChildren(s)
	}
}

type TanhContext struct {
	FunctionContext
}

func NewTanhContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TanhContext {
	var p = new(TanhContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *TanhContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TanhContext) TANH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserTANH, 0)
}

func (s *TanhContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *TanhContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *TanhContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *TanhContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterTanh(s)
	}
}

func (s *TanhContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitTanh(s)
	}
}

func (s *TanhContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitTanh(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArctanContext struct {
	FunctionContext
}

func NewArctanContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArctanContext {
	var p = new(ArctanContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArctanContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArctanContext) ARCTAN() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCTAN, 0)
}

func (s *ArctanContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArctanContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArctanContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArctanContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArctan(s)
	}
}

func (s *ArctanContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArctan(s)
	}
}

func (s *ArctanContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArctan(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArccoshContext struct {
	FunctionContext
}

func NewArccoshContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArccoshContext {
	var p = new(ArccoshContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArccoshContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArccoshContext) ARCCOSH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCCOSH, 0)
}

func (s *ArccoshContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArccoshContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArccoshContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArccoshContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArccosh(s)
	}
}

func (s *ArccoshContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArccosh(s)
	}
}

func (s *ArccoshContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArccosh(s)

	default:
		return t.VisitChildren(s)
	}
}

type RootContext struct {
	FunctionContext
}

func NewRootContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *RootContext {
	var p = new(RootContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *RootContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RootContext) ROOT() antlr.TerminalNode {
	return s.GetToken(ExpressionParserROOT, 0)
}

func (s *RootContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *RootContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *RootContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *RootContext) COMMA() antlr.TerminalNode {
	return s.GetToken(ExpressionParserCOMMA, 0)
}

func (s *RootContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *RootContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterRoot(s)
	}
}

func (s *RootContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitRoot(s)
	}
}

func (s *RootContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitRoot(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArctanhContext struct {
	FunctionContext
}

func NewArctanhContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArctanhContext {
	var p = new(ArctanhContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArctanhContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArctanhContext) ARCTANH() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCTANH, 0)
}

func (s *ArctanhContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArctanhContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArctanhContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArctanhContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArctanh(s)
	}
}

func (s *ArctanhContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArctanh(s)
	}
}

func (s *ArctanhContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArctanh(s)

	default:
		return t.VisitChildren(s)
	}
}

type SinContext struct {
	FunctionContext
}

func NewSinContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SinContext {
	var p = new(SinContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *SinContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SinContext) SIN() antlr.TerminalNode {
	return s.GetToken(ExpressionParserSIN, 0)
}

func (s *SinContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *SinContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *SinContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *SinContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterSin(s)
	}
}

func (s *SinContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitSin(s)
	}
}

func (s *SinContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitSin(s)

	default:
		return t.VisitChildren(s)
	}
}

type ExpContext struct {
	FunctionContext
}

func NewExpContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ExpContext {
	var p = new(ExpContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ExpContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpContext) POW() antlr.TerminalNode {
	return s.GetToken(ExpressionParserPOW, 0)
}

func (s *ExpContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ExpContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ExpContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ExpContext) COMMA() antlr.TerminalNode {
	return s.GetToken(ExpressionParserCOMMA, 0)
}

func (s *ExpContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ExpContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterExp(s)
	}
}

func (s *ExpContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitExp(s)
	}
}

func (s *ExpContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitExp(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArcsinContext struct {
	FunctionContext
}

func NewArcsinContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArcsinContext {
	var p = new(ArcsinContext)

	InitEmptyFunctionContext(&p.FunctionContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionContext))

	return p
}

func (s *ArcsinContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArcsinContext) ARCSIN() antlr.TerminalNode {
	return s.GetToken(ExpressionParserARCSIN, 0)
}

func (s *ArcsinContext) LPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserLPAR, 0)
}

func (s *ArcsinContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ArcsinContext) RPAR() antlr.TerminalNode {
	return s.GetToken(ExpressionParserRPAR, 0)
}

func (s *ArcsinContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterArcsin(s)
	}
}

func (s *ArcsinContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitArcsin(s)
	}
}

func (s *ArcsinContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitArcsin(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ExpressionParser) Function() (localctx IFunctionContext) {
	localctx = NewFunctionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, ExpressionParserRULE_function)
	p.SetState(151)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case ExpressionParserPOW:
		localctx = NewExpContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(70)
			p.Match(ExpressionParserPOW)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(71)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(72)
			p.expression(0)
		}
		{
			p.SetState(73)
			p.Match(ExpressionParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(74)
			p.expression(0)
		}
		{
			p.SetState(75)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserROOT:
		localctx = NewRootContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(77)
			p.Match(ExpressionParserROOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(78)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(79)
			p.expression(0)
		}
		{
			p.SetState(80)
			p.Match(ExpressionParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(81)
			p.expression(0)
		}
		{
			p.SetState(82)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserLOG:
		localctx = NewLogContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(84)
			p.Match(ExpressionParserLOG)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(85)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(86)
			p.expression(0)
		}
		{
			p.SetState(87)
			p.Match(ExpressionParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(88)
			p.expression(0)
		}
		{
			p.SetState(89)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserSIN:
		localctx = NewSinContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(91)
			p.Match(ExpressionParserSIN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(92)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(93)
			p.expression(0)
		}
		{
			p.SetState(94)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserCOS:
		localctx = NewCosContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(96)
			p.Match(ExpressionParserCOS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(97)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(98)
			p.expression(0)
		}
		{
			p.SetState(99)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserTAN:
		localctx = NewTanContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(101)
			p.Match(ExpressionParserTAN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(102)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(103)
			p.expression(0)
		}
		{
			p.SetState(104)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCSIN:
		localctx = NewArcsinContext(p, localctx)
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(106)
			p.Match(ExpressionParserARCSIN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(107)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(108)
			p.expression(0)
		}
		{
			p.SetState(109)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCCOS:
		localctx = NewArccosContext(p, localctx)
		p.EnterOuterAlt(localctx, 8)
		{
			p.SetState(111)
			p.Match(ExpressionParserARCCOS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(112)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(113)
			p.expression(0)
		}
		{
			p.SetState(114)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCTAN:
		localctx = NewArctanContext(p, localctx)
		p.EnterOuterAlt(localctx, 9)
		{
			p.SetState(116)
			p.Match(ExpressionParserARCTAN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(117)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(118)
			p.expression(0)
		}
		{
			p.SetState(119)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserSINH:
		localctx = NewSinhContext(p, localctx)
		p.EnterOuterAlt(localctx, 10)
		{
			p.SetState(121)
			p.Match(ExpressionParserSINH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(122)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(123)
			p.expression(0)
		}
		{
			p.SetState(124)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserCOSH:
		localctx = NewCoshContext(p, localctx)
		p.EnterOuterAlt(localctx, 11)
		{
			p.SetState(126)
			p.Match(ExpressionParserCOSH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(127)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(128)
			p.expression(0)
		}
		{
			p.SetState(129)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserTANH:
		localctx = NewTanhContext(p, localctx)
		p.EnterOuterAlt(localctx, 12)
		{
			p.SetState(131)
			p.Match(ExpressionParserTANH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(132)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(133)
			p.expression(0)
		}
		{
			p.SetState(134)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCSINH:
		localctx = NewArcsinhContext(p, localctx)
		p.EnterOuterAlt(localctx, 13)
		{
			p.SetState(136)
			p.Match(ExpressionParserARCSINH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(137)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(138)
			p.expression(0)
		}
		{
			p.SetState(139)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCCOSH:
		localctx = NewArccoshContext(p, localctx)
		p.EnterOuterAlt(localctx, 14)
		{
			p.SetState(141)
			p.Match(ExpressionParserARCCOSH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(142)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(143)
			p.expression(0)
		}
		{
			p.SetState(144)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ExpressionParserARCTANH:
		localctx = NewArctanhContext(p, localctx)
		p.EnterOuterAlt(localctx, 15)
		{
			p.SetState(146)
			p.Match(ExpressionParserARCTANH)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(147)
			p.Match(ExpressionParserLPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(148)
			p.expression(0)
		}
		{
			p.SetState(149)
			p.Match(ExpressionParserRPAR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IConstantContext is an interface to support dynamic dispatch.
type IConstantContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	E() antlr.TerminalNode
	PI() antlr.TerminalNode

	// IsConstantContext differentiates from other interfaces.
	IsConstantContext()
}

type ConstantContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyConstantContext() *ConstantContext {
	var p = new(ConstantContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_constant
	return p
}

func InitEmptyConstantContext(p *ConstantContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ExpressionParserRULE_constant
}

func (*ConstantContext) IsConstantContext() {}

func NewConstantContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ConstantContext {
	var p = new(ConstantContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ExpressionParserRULE_constant

	return p
}

func (s *ConstantContext) GetParser() antlr.Parser { return s.parser }

func (s *ConstantContext) E() antlr.TerminalNode {
	return s.GetToken(ExpressionParserE, 0)
}

func (s *ConstantContext) PI() antlr.TerminalNode {
	return s.GetToken(ExpressionParserPI, 0)
}

func (s *ConstantContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConstantContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ConstantContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.EnterConstant(s)
	}
}

func (s *ConstantContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ExpressionListener); ok {
		listenerT.ExitConstant(s)
	}
}

func (s *ConstantContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ExpressionVisitor:
		return t.VisitConstant(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ExpressionParser) Constant() (localctx IConstantContext) {
	localctx = NewConstantContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, ExpressionParserRULE_constant)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(153)
		_la = p.GetTokenStream().LA(1)

		if !(_la == ExpressionParserPI || _la == ExpressionParserE) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *ExpressionParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 1:
		var t *ExpressionContext = nil
		if localctx != nil {
			t = localctx.(*ExpressionContext)
		}
		return p.Expression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *ExpressionParser) Expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 15)

	case 1:
		return p.Precpred(p.GetParserRuleContext(), 14)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 13)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 12)

	case 4:
		return p.Precpred(p.GetParserRuleContext(), 11)

	case 5:
		return p.Precpred(p.GetParserRuleContext(), 10)

	case 6:
		return p.Precpred(p.GetParserRuleContext(), 9)

	case 7:
		return p.Precpred(p.GetParserRuleContext(), 8)

	case 8:
		return p.Precpred(p.GetParserRuleContext(), 7)

	case 9:
		return p.Precpred(p.GetParserRuleContext(), 6)

	case 10:
		return p.Precpred(p.GetParserRuleContext(), 5)

	case 11:
		return p.Precpred(p.GetParserRuleContext(), 4)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
