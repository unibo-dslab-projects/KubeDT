package main

import (
	"unibo-dslab-projects.github.io/dsddt/internal/controller"
	"unibo-dslab-projects.github.io/dsddt/proto/ast"
)

func main() {
	expression := "{{x}}"
	parsed, _ := controller.ParseExpression(expression)
	context := ast.Context_builder{
		Expression: parsed,
		Context:    make(map[string]string),
	}.Build()
	serialized, _ := controller.SerializeForEnvVar(context)
	println(serialized)
}
