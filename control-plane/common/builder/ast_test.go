package builder

import (
	"fmt"
	"testing"

	"unibo-dslab-projects.github.io/dsddt/expressions"
	"unibo-dslab-projects.github.io/dsddt/proto"
)

var biSymbols = map[proto.BiFunctionKind]string{
	proto.BiFunctionKind_FUNCTION_PLUS:        "+",
	proto.BiFunctionKind_FUNCTION_MINUS:       "-",
	proto.BiFunctionKind_FUNCTION_TIMES:       "*",
	proto.BiFunctionKind_FUNCTION_DIV:         "/",
	proto.BiFunctionKind_FUNCTION_GREAT:       ">",
	proto.BiFunctionKind_FUNCTION_LESS:        "<",
	proto.BiFunctionKind_FUNCTION_GREAT_EQUAL: ">=",
	proto.BiFunctionKind_FUNCTION_LESS_EQUAL:  "<=",
	proto.BiFunctionKind_FUNCTION_EQUALS:      "==",
	proto.BiFunctionKind_FUNCTION_NOT_EQUALS:  "!=",
	proto.BiFunctionKind_FUNCTION_AND:         "&&",
	proto.BiFunctionKind_FUNCTION_OR:          "||",
}

// show prints an expression fully parenthesised, so that tests can check how it was grouped.
func show(e *proto.Expression) string {
	if f := e.GetFunction(); f != nil {
		if bi := f.GetBi(); bi != nil {
			return fmt.Sprintf("(%s %s %s)", show(bi.GetFirst()), biSymbols[bi.GetKind()], show(bi.GetSecond()))
		}
		single := f.GetSingle()
		if single.GetKind() == proto.SingleFunctionKind_FUNCTION_NOT {
			return "!" + show(single.GetOperand())
		}
		return fmt.Sprintf("%s(%s)", single.GetKind(), show(single.GetOperand()))
	}
	if variable := e.GetVariable(); variable != nil {
		return variable.GetName()
	}
	if immediate := e.GetImmediate(); immediate != nil {
		if immediate.HasFloat() {
			return fmt.Sprint(immediate.GetFloat())
		}
		return fmt.Sprint(immediate.GetInteger())
	}
	return e.GetConstant().String()
}

func parse(t *testing.T, expression string) *proto.Expression {
	t.Helper()
	v := expressions.ExpressionVisitorImpl{Variables: map[string]expressions.ExpressionType{
		"a": expressions.TypeInt, "b": expressions.TypeInt, "c": expressions.TypeInt,
		"p": expressions.TypeBool, "q": expressions.TypeBool,
	}}
	parsed, err := parseExpression(expression, &v)
	if err != nil {
		t.Fatalf("parsing %q: %s", expression, err)
	}
	return parsed
}

func TestOperatorPrecedenceAndAssociativity(t *testing.T) {
	for expression, want := range map[string]string{
		// Same level: left to right.
		"{{a}} - {{b}} + {{c}}": "((a - b) + c)",
		"{{a}} + {{b}} - {{c}}": "((a + b) - c)",
		"{{a}} / {{b}} * {{c}}": "((a / b) * c)",
		"{{a}} * {{b}} / {{c}}": "((a * b) / c)",
		"{{a}} - {{b}} - {{c}}": "((a - b) - c)",
		// Different levels.
		"{{a}} + {{b}} * {{c}}":          "(a + (b * c))",
		"{{a}} * {{b}} + {{c}}":          "((a * b) + c)",
		"{{a}} + {{b}} > {{c}}":          "((a + b) > c)",
		"{{a}} > {{b}} == {{p}}":         "((a > b) == p)",
		"{{p}} || {{q}} && {{p}}":        "(p || (q && p))",
		"{{a}} < {{b}} && {{b}} < {{c}}": "((a < b) && (b < c))",
		// Negation binds tighter than any binary operator.
		"!{{p}} && {{q}}":   "(!p && q)",
		"!{{p}} || {{q}}":   "(!p || q)",
		"!({{p}} && {{q}})": "!(p && q)",
		// Unary minus is part of the literal.
		"{{a}} - -1": "(a - -1)",
	} {
		t.Run(expression, func(t *testing.T) {
			if got := show(parse(t, expression)); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestLiteralTypes(t *testing.T) {
	for expression, want := range map[string]proto.Type{
		"2":           proto.Type_INT,
		"-2":          proto.Type_INT,
		"2.5":         proto.Type_FLOAT,
		"-2.5":        proto.Type_FLOAT,
		"{{a}} * 1.5": proto.Type_FLOAT,
		"{{a}} * 2":   proto.Type_INT,
	} {
		t.Run(expression, func(t *testing.T) {
			if got := parse(t, expression).GetType(); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}
