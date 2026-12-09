package builder

import (
	"fmt"
	"testing"

	"unibo-dslab-projects.github.io/kubedt/expressions"
	"unibo-dslab-projects.github.io/kubedt/proto"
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

func TestFunctionsCompileToTheirOperation(t *testing.T) {
	for name, want := range map[string]proto.SingleFunctionKind{
		"sin":     proto.SingleFunctionKind_FUNCTION_SIN,
		"cos":     proto.SingleFunctionKind_FUNCTION_COS,
		"tan":     proto.SingleFunctionKind_FUNCTION_TAN,
		"arcsin":  proto.SingleFunctionKind_FUNCTION_ARCSIN,
		"arccos":  proto.SingleFunctionKind_FUNCTION_ARCCOS,
		"arctan":  proto.SingleFunctionKind_FUNCTION_ARCTAN,
		"sinh":    proto.SingleFunctionKind_FUNCTION_SINH,
		"cosh":    proto.SingleFunctionKind_FUNCTION_COSH,
		"tanh":    proto.SingleFunctionKind_FUNCTION_TANH,
		"arcsinh": proto.SingleFunctionKind_FUNCTION_ARCSINH,
		"arccosh": proto.SingleFunctionKind_FUNCTION_ARCCOSH,
		"arctanh": proto.SingleFunctionKind_FUNCTION_ARCTANH,
	} {
		t.Run(name, func(t *testing.T) {
			if got := parse(t, name+"({{a}})").GetFunction().GetSingle().GetKind(); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
	for name, want := range map[string]proto.BiFunctionKind{
		"pow":  proto.BiFunctionKind_FUNCTION_POW,
		"root": proto.BiFunctionKind_FUNCTION_ROOT,
		"log":  proto.BiFunctionKind_FUNCTION_LOG,
	} {
		t.Run(name, func(t *testing.T) {
			if got := parse(t, name+"({{a}}, 2)").GetFunction().GetBi().GetKind(); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestLiteralsMayBeZeroOrStartWithZero(t *testing.T) {
	for expression, want := range map[string]string{
		"0":           "0",
		"0.5":         "0.5",
		"-0.25":       "-0.25",
		"10":          "10",
		"{{a}} * 0.5": "(a * 0.5)",
		"{{a}} + 0":   "(a + 0)",
	} {
		t.Run(expression, func(t *testing.T) {
			if got := show(parse(t, expression)); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestUnknownCharactersAreErrors(t *testing.T) {
	for _, expression := range []string{"{{a}} + 1 $", "{{a}} + 1 #", "{{a}} @ 1", "{{a}} + 1;"} {
		t.Run(expression, func(t *testing.T) {
			v := expressions.ExpressionVisitorImpl{Variables: map[string]expressions.ExpressionType{"a": expressions.TypeInt}}
			if _, err := parseExpression(expression, &v); err == nil {
				t.Errorf("expected an error for %q", expression)
			}
		})
	}
}
