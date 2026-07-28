// Code generated from Expression.g4 by ANTLR 4.13.2. DO NOT EDIT.

package expressions

import (
	"fmt"
	"github.com/antlr4-go/antlr/v4"
	"sync"
	"unicode"
)

// Suppress unused import error
var _ = fmt.Printf
var _ = sync.Once{}
var _ = unicode.IsLetter

type ExpressionLexer struct {
	*antlr.BaseLexer
	channelNames []string
	modeNames    []string
	// TODO: EOF string
}

var ExpressionLexerLexerStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	ChannelNames           []string
	ModeNames              []string
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func expressionlexerLexerInit() {
	staticData := &ExpressionLexerLexerStaticData
	staticData.ChannelNames = []string{
		"DEFAULT_TOKEN_CHANNEL", "HIDDEN",
	}
	staticData.ModeNames = []string{
		"DEFAULT_MODE",
	}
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
		"WHITESP", "COMMA", "LPAR", "RPAR", "NUMBER", "DECIMAL", "PLUS", "MINUS",
		"TIMES", "DIV", "GREAT", "LESS", "GE", "LE", "EQ", "NE", "AND", "OR",
		"NOT", "VARSTART", "VAREND", "POW", "ROOT", "LOG", "FACT", "SIN", "COS",
		"TAN", "ARCSIN", "ARCCOS", "ARCTAN", "SINH", "COSH", "TANH", "ARCSINH",
		"ARCCOSH", "ARCTANH", "PI", "E", "VAR",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 40, 254, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7,
		20, 2, 21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25,
		2, 26, 7, 26, 2, 27, 7, 27, 2, 28, 7, 28, 2, 29, 7, 29, 2, 30, 7, 30, 2,
		31, 7, 31, 2, 32, 7, 32, 2, 33, 7, 33, 2, 34, 7, 34, 2, 35, 7, 35, 2, 36,
		7, 36, 2, 37, 7, 37, 2, 38, 7, 38, 2, 39, 7, 39, 1, 0, 4, 0, 83, 8, 0,
		11, 0, 12, 0, 84, 1, 0, 1, 0, 1, 1, 1, 1, 1, 2, 1, 2, 1, 3, 1, 3, 1, 4,
		1, 4, 5, 4, 97, 8, 4, 10, 4, 12, 4, 100, 9, 4, 1, 5, 1, 5, 5, 5, 104, 8,
		5, 10, 5, 12, 5, 107, 9, 5, 1, 5, 1, 5, 4, 5, 111, 8, 5, 11, 5, 12, 5,
		112, 1, 6, 1, 6, 1, 7, 1, 7, 1, 8, 1, 8, 1, 9, 1, 9, 1, 10, 1, 10, 1, 11,
		1, 11, 1, 12, 1, 12, 1, 12, 1, 13, 1, 13, 1, 13, 1, 14, 1, 14, 1, 14, 1,
		15, 1, 15, 1, 15, 1, 16, 1, 16, 1, 16, 1, 17, 1, 17, 1, 17, 1, 18, 1, 18,
		1, 19, 1, 19, 1, 19, 1, 20, 1, 20, 1, 20, 1, 21, 1, 21, 1, 21, 1, 21, 1,
		22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 23, 1, 23, 1, 23, 1, 23, 1, 24, 1, 24,
		1, 24, 1, 24, 1, 24, 1, 25, 1, 25, 1, 25, 1, 25, 1, 26, 1, 26, 1, 26, 1,
		26, 1, 27, 1, 27, 1, 27, 1, 27, 1, 28, 1, 28, 1, 28, 1, 28, 1, 28, 1, 28,
		1, 28, 1, 29, 1, 29, 1, 29, 1, 29, 1, 29, 1, 29, 1, 29, 1, 30, 1, 30, 1,
		30, 1, 30, 1, 30, 1, 30, 1, 30, 1, 31, 1, 31, 1, 31, 1, 31, 1, 31, 1, 32,
		1, 32, 1, 32, 1, 32, 1, 32, 1, 33, 1, 33, 1, 33, 1, 33, 1, 33, 1, 34, 1,
		34, 1, 34, 1, 34, 1, 34, 1, 34, 1, 34, 1, 34, 1, 35, 1, 35, 1, 35, 1, 35,
		1, 35, 1, 35, 1, 35, 1, 35, 1, 36, 1, 36, 1, 36, 1, 36, 1, 36, 1, 36, 1,
		36, 1, 36, 1, 37, 1, 37, 1, 37, 1, 38, 1, 38, 1, 39, 1, 39, 5, 39, 250,
		8, 39, 10, 39, 12, 39, 253, 9, 39, 0, 0, 40, 1, 1, 3, 2, 5, 3, 7, 4, 9,
		5, 11, 6, 13, 7, 15, 8, 17, 9, 19, 10, 21, 11, 23, 12, 25, 13, 27, 14,
		29, 15, 31, 16, 33, 17, 35, 18, 37, 19, 39, 20, 41, 21, 43, 22, 45, 23,
		47, 24, 49, 25, 51, 26, 53, 27, 55, 28, 57, 29, 59, 30, 61, 31, 63, 32,
		65, 33, 67, 34, 69, 35, 71, 36, 73, 37, 75, 38, 77, 39, 79, 40, 1, 0, 3,
		3, 0, 9, 10, 13, 13, 32, 32, 2, 0, 65, 90, 97, 122, 5, 0, 45, 46, 48, 57,
		65, 90, 95, 95, 97, 122, 258, 0, 1, 1, 0, 0, 0, 0, 3, 1, 0, 0, 0, 0, 5,
		1, 0, 0, 0, 0, 7, 1, 0, 0, 0, 0, 9, 1, 0, 0, 0, 0, 11, 1, 0, 0, 0, 0, 13,
		1, 0, 0, 0, 0, 15, 1, 0, 0, 0, 0, 17, 1, 0, 0, 0, 0, 19, 1, 0, 0, 0, 0,
		21, 1, 0, 0, 0, 0, 23, 1, 0, 0, 0, 0, 25, 1, 0, 0, 0, 0, 27, 1, 0, 0, 0,
		0, 29, 1, 0, 0, 0, 0, 31, 1, 0, 0, 0, 0, 33, 1, 0, 0, 0, 0, 35, 1, 0, 0,
		0, 0, 37, 1, 0, 0, 0, 0, 39, 1, 0, 0, 0, 0, 41, 1, 0, 0, 0, 0, 43, 1, 0,
		0, 0, 0, 45, 1, 0, 0, 0, 0, 47, 1, 0, 0, 0, 0, 49, 1, 0, 0, 0, 0, 51, 1,
		0, 0, 0, 0, 53, 1, 0, 0, 0, 0, 55, 1, 0, 0, 0, 0, 57, 1, 0, 0, 0, 0, 59,
		1, 0, 0, 0, 0, 61, 1, 0, 0, 0, 0, 63, 1, 0, 0, 0, 0, 65, 1, 0, 0, 0, 0,
		67, 1, 0, 0, 0, 0, 69, 1, 0, 0, 0, 0, 71, 1, 0, 0, 0, 0, 73, 1, 0, 0, 0,
		0, 75, 1, 0, 0, 0, 0, 77, 1, 0, 0, 0, 0, 79, 1, 0, 0, 0, 1, 82, 1, 0, 0,
		0, 3, 88, 1, 0, 0, 0, 5, 90, 1, 0, 0, 0, 7, 92, 1, 0, 0, 0, 9, 94, 1, 0,
		0, 0, 11, 101, 1, 0, 0, 0, 13, 114, 1, 0, 0, 0, 15, 116, 1, 0, 0, 0, 17,
		118, 1, 0, 0, 0, 19, 120, 1, 0, 0, 0, 21, 122, 1, 0, 0, 0, 23, 124, 1,
		0, 0, 0, 25, 126, 1, 0, 0, 0, 27, 129, 1, 0, 0, 0, 29, 132, 1, 0, 0, 0,
		31, 135, 1, 0, 0, 0, 33, 138, 1, 0, 0, 0, 35, 141, 1, 0, 0, 0, 37, 144,
		1, 0, 0, 0, 39, 146, 1, 0, 0, 0, 41, 149, 1, 0, 0, 0, 43, 152, 1, 0, 0,
		0, 45, 156, 1, 0, 0, 0, 47, 161, 1, 0, 0, 0, 49, 165, 1, 0, 0, 0, 51, 170,
		1, 0, 0, 0, 53, 174, 1, 0, 0, 0, 55, 178, 1, 0, 0, 0, 57, 182, 1, 0, 0,
		0, 59, 189, 1, 0, 0, 0, 61, 196, 1, 0, 0, 0, 63, 203, 1, 0, 0, 0, 65, 208,
		1, 0, 0, 0, 67, 213, 1, 0, 0, 0, 69, 218, 1, 0, 0, 0, 71, 226, 1, 0, 0,
		0, 73, 234, 1, 0, 0, 0, 75, 242, 1, 0, 0, 0, 77, 245, 1, 0, 0, 0, 79, 247,
		1, 0, 0, 0, 81, 83, 7, 0, 0, 0, 82, 81, 1, 0, 0, 0, 83, 84, 1, 0, 0, 0,
		84, 82, 1, 0, 0, 0, 84, 85, 1, 0, 0, 0, 85, 86, 1, 0, 0, 0, 86, 87, 6,
		0, 0, 0, 87, 2, 1, 0, 0, 0, 88, 89, 5, 44, 0, 0, 89, 4, 1, 0, 0, 0, 90,
		91, 5, 40, 0, 0, 91, 6, 1, 0, 0, 0, 92, 93, 5, 41, 0, 0, 93, 8, 1, 0, 0,
		0, 94, 98, 2, 49, 57, 0, 95, 97, 2, 48, 57, 0, 96, 95, 1, 0, 0, 0, 97,
		100, 1, 0, 0, 0, 98, 96, 1, 0, 0, 0, 98, 99, 1, 0, 0, 0, 99, 10, 1, 0,
		0, 0, 100, 98, 1, 0, 0, 0, 101, 105, 2, 49, 57, 0, 102, 104, 2, 48, 57,
		0, 103, 102, 1, 0, 0, 0, 104, 107, 1, 0, 0, 0, 105, 103, 1, 0, 0, 0, 105,
		106, 1, 0, 0, 0, 106, 108, 1, 0, 0, 0, 107, 105, 1, 0, 0, 0, 108, 110,
		5, 46, 0, 0, 109, 111, 2, 48, 57, 0, 110, 109, 1, 0, 0, 0, 111, 112, 1,
		0, 0, 0, 112, 110, 1, 0, 0, 0, 112, 113, 1, 0, 0, 0, 113, 12, 1, 0, 0,
		0, 114, 115, 5, 43, 0, 0, 115, 14, 1, 0, 0, 0, 116, 117, 5, 45, 0, 0, 117,
		16, 1, 0, 0, 0, 118, 119, 5, 42, 0, 0, 119, 18, 1, 0, 0, 0, 120, 121, 5,
		47, 0, 0, 121, 20, 1, 0, 0, 0, 122, 123, 5, 62, 0, 0, 123, 22, 1, 0, 0,
		0, 124, 125, 5, 60, 0, 0, 125, 24, 1, 0, 0, 0, 126, 127, 5, 62, 0, 0, 127,
		128, 5, 61, 0, 0, 128, 26, 1, 0, 0, 0, 129, 130, 5, 60, 0, 0, 130, 131,
		5, 61, 0, 0, 131, 28, 1, 0, 0, 0, 132, 133, 5, 61, 0, 0, 133, 134, 5, 61,
		0, 0, 134, 30, 1, 0, 0, 0, 135, 136, 5, 33, 0, 0, 136, 137, 5, 61, 0, 0,
		137, 32, 1, 0, 0, 0, 138, 139, 5, 38, 0, 0, 139, 140, 5, 38, 0, 0, 140,
		34, 1, 0, 0, 0, 141, 142, 5, 124, 0, 0, 142, 143, 5, 124, 0, 0, 143, 36,
		1, 0, 0, 0, 144, 145, 5, 33, 0, 0, 145, 38, 1, 0, 0, 0, 146, 147, 5, 123,
		0, 0, 147, 148, 5, 123, 0, 0, 148, 40, 1, 0, 0, 0, 149, 150, 5, 125, 0,
		0, 150, 151, 5, 125, 0, 0, 151, 42, 1, 0, 0, 0, 152, 153, 5, 112, 0, 0,
		153, 154, 5, 111, 0, 0, 154, 155, 5, 119, 0, 0, 155, 44, 1, 0, 0, 0, 156,
		157, 5, 114, 0, 0, 157, 158, 5, 111, 0, 0, 158, 159, 5, 111, 0, 0, 159,
		160, 5, 116, 0, 0, 160, 46, 1, 0, 0, 0, 161, 162, 5, 108, 0, 0, 162, 163,
		5, 111, 0, 0, 163, 164, 5, 103, 0, 0, 164, 48, 1, 0, 0, 0, 165, 166, 5,
		102, 0, 0, 166, 167, 5, 97, 0, 0, 167, 168, 5, 99, 0, 0, 168, 169, 5, 116,
		0, 0, 169, 50, 1, 0, 0, 0, 170, 171, 5, 115, 0, 0, 171, 172, 5, 105, 0,
		0, 172, 173, 5, 110, 0, 0, 173, 52, 1, 0, 0, 0, 174, 175, 5, 99, 0, 0,
		175, 176, 5, 111, 0, 0, 176, 177, 5, 115, 0, 0, 177, 54, 1, 0, 0, 0, 178,
		179, 5, 116, 0, 0, 179, 180, 5, 97, 0, 0, 180, 181, 5, 110, 0, 0, 181,
		56, 1, 0, 0, 0, 182, 183, 5, 97, 0, 0, 183, 184, 5, 114, 0, 0, 184, 185,
		5, 99, 0, 0, 185, 186, 5, 115, 0, 0, 186, 187, 5, 105, 0, 0, 187, 188,
		5, 110, 0, 0, 188, 58, 1, 0, 0, 0, 189, 190, 5, 97, 0, 0, 190, 191, 5,
		114, 0, 0, 191, 192, 5, 99, 0, 0, 192, 193, 5, 99, 0, 0, 193, 194, 5, 111,
		0, 0, 194, 195, 5, 115, 0, 0, 195, 60, 1, 0, 0, 0, 196, 197, 5, 97, 0,
		0, 197, 198, 5, 114, 0, 0, 198, 199, 5, 99, 0, 0, 199, 200, 5, 116, 0,
		0, 200, 201, 5, 97, 0, 0, 201, 202, 5, 110, 0, 0, 202, 62, 1, 0, 0, 0,
		203, 204, 5, 115, 0, 0, 204, 205, 5, 105, 0, 0, 205, 206, 5, 110, 0, 0,
		206, 207, 5, 104, 0, 0, 207, 64, 1, 0, 0, 0, 208, 209, 5, 99, 0, 0, 209,
		210, 5, 111, 0, 0, 210, 211, 5, 115, 0, 0, 211, 212, 5, 104, 0, 0, 212,
		66, 1, 0, 0, 0, 213, 214, 5, 116, 0, 0, 214, 215, 5, 97, 0, 0, 215, 216,
		5, 110, 0, 0, 216, 217, 5, 104, 0, 0, 217, 68, 1, 0, 0, 0, 218, 219, 5,
		97, 0, 0, 219, 220, 5, 114, 0, 0, 220, 221, 5, 99, 0, 0, 221, 222, 5, 115,
		0, 0, 222, 223, 5, 105, 0, 0, 223, 224, 5, 110, 0, 0, 224, 225, 5, 104,
		0, 0, 225, 70, 1, 0, 0, 0, 226, 227, 5, 97, 0, 0, 227, 228, 5, 114, 0,
		0, 228, 229, 5, 99, 0, 0, 229, 230, 5, 99, 0, 0, 230, 231, 5, 111, 0, 0,
		231, 232, 5, 115, 0, 0, 232, 233, 5, 104, 0, 0, 233, 72, 1, 0, 0, 0, 234,
		235, 5, 97, 0, 0, 235, 236, 5, 114, 0, 0, 236, 237, 5, 99, 0, 0, 237, 238,
		5, 116, 0, 0, 238, 239, 5, 97, 0, 0, 239, 240, 5, 110, 0, 0, 240, 241,
		5, 104, 0, 0, 241, 74, 1, 0, 0, 0, 242, 243, 5, 112, 0, 0, 243, 244, 5,
		105, 0, 0, 244, 76, 1, 0, 0, 0, 245, 246, 5, 101, 0, 0, 246, 78, 1, 0,
		0, 0, 247, 251, 7, 1, 0, 0, 248, 250, 7, 2, 0, 0, 249, 248, 1, 0, 0, 0,
		250, 253, 1, 0, 0, 0, 251, 249, 1, 0, 0, 0, 251, 252, 1, 0, 0, 0, 252,
		80, 1, 0, 0, 0, 253, 251, 1, 0, 0, 0, 6, 0, 84, 98, 105, 112, 251, 1, 0,
		1, 0,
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

// ExpressionLexerInit initializes any static state used to implement ExpressionLexer. By default the
// static state used to implement the lexer is lazily initialized during the first call to
// NewExpressionLexer(). You can call this function if you wish to initialize the static state ahead
// of time.
func ExpressionLexerInit() {
	staticData := &ExpressionLexerLexerStaticData
	staticData.once.Do(expressionlexerLexerInit)
}

// NewExpressionLexer produces a new lexer instance for the optional input antlr.CharStream.
func NewExpressionLexer(input antlr.CharStream) *ExpressionLexer {
	ExpressionLexerInit()
	l := new(ExpressionLexer)
	l.BaseLexer = antlr.NewBaseLexer(input)
	staticData := &ExpressionLexerLexerStaticData
	l.Interpreter = antlr.NewLexerATNSimulator(l, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	l.channelNames = staticData.ChannelNames
	l.modeNames = staticData.ModeNames
	l.RuleNames = staticData.RuleNames
	l.LiteralNames = staticData.LiteralNames
	l.SymbolicNames = staticData.SymbolicNames
	l.GrammarFileName = "Expression.g4"
	// TODO: l.EOF = antlr.TokenEOF

	return l
}

// ExpressionLexer tokens.
const (
	ExpressionLexerWHITESP  = 1
	ExpressionLexerCOMMA    = 2
	ExpressionLexerLPAR     = 3
	ExpressionLexerRPAR     = 4
	ExpressionLexerNUMBER   = 5
	ExpressionLexerDECIMAL  = 6
	ExpressionLexerPLUS     = 7
	ExpressionLexerMINUS    = 8
	ExpressionLexerTIMES    = 9
	ExpressionLexerDIV      = 10
	ExpressionLexerGREAT    = 11
	ExpressionLexerLESS     = 12
	ExpressionLexerGE       = 13
	ExpressionLexerLE       = 14
	ExpressionLexerEQ       = 15
	ExpressionLexerNE       = 16
	ExpressionLexerAND      = 17
	ExpressionLexerOR       = 18
	ExpressionLexerNOT      = 19
	ExpressionLexerVARSTART = 20
	ExpressionLexerVAREND   = 21
	ExpressionLexerPOW      = 22
	ExpressionLexerROOT     = 23
	ExpressionLexerLOG      = 24
	ExpressionLexerFACT     = 25
	ExpressionLexerSIN      = 26
	ExpressionLexerCOS      = 27
	ExpressionLexerTAN      = 28
	ExpressionLexerARCSIN   = 29
	ExpressionLexerARCCOS   = 30
	ExpressionLexerARCTAN   = 31
	ExpressionLexerSINH     = 32
	ExpressionLexerCOSH     = 33
	ExpressionLexerTANH     = 34
	ExpressionLexerARCSINH  = 35
	ExpressionLexerARCCOSH  = 36
	ExpressionLexerARCTANH  = 37
	ExpressionLexerPI       = 38
	ExpressionLexerE        = 39
	ExpressionLexerVAR      = 40
)
