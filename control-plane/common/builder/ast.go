package builder

import (
	"errors"

	"github.com/antlr4-go/antlr/v4"
	"unibo-dslab-projects.github.io/kubedt/expressions"
	"unibo-dslab-projects.github.io/kubedt/proto"
)

type LoggingErrorListener struct {
	errors []string
}

func (l *LoggingErrorListener) SyntaxError(_ antlr.Recognizer, _ interface{}, _, _ int, msg string, _ antlr.RecognitionException) {
	l.errors = append(l.errors, msg)
}

func (l *LoggingErrorListener) ReportAmbiguity(_ antlr.Parser, _ *antlr.DFA, _, _ int, _ bool, _ *antlr.BitSet, _ *antlr.ATNConfigSet) {
}

func (l *LoggingErrorListener) ReportAttemptingFullContext(_ antlr.Parser, _ *antlr.DFA, _, _ int, _ *antlr.BitSet, _ *antlr.ATNConfigSet) {
}

func (l *LoggingErrorListener) ReportContextSensitivity(_ antlr.Parser, _ *antlr.DFA, _, _, _ int, _ *antlr.ATNConfigSet) {
}

func parseExpression(expression string, v *expressions.ExpressionVisitorImpl) (*proto.Expression, error) {
	is := antlr.NewInputStream(expression)

	errorListener := LoggingErrorListener{errors: make([]string, 0)}

	// Create the Lexer. Unknown characters must be errors too: by default they are only printed
	// and then dropped, so "{{a}} + 1 $" would be accepted as "{{a}} + 1".
	lexer := expressions.NewExpressionLexer(is)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(&errorListener)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

	// Create the Parser
	p := expressions.NewExpressionParser(stream)

	// Finally parse the expression
	p.BuildParseTrees = true
	p.AddErrorListener(antlr.NewDiagnosticErrorListener(true))
	p.AddErrorListener(&errorListener)

	tree := p.Rule_()
	if len(errorListener.errors) > 0 {
		return nil, errors.New(errorListener.errors[0])
	}

	return v.Visit(tree)
}
