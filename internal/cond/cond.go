package cond

import (
	"fmt"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
	"github.com/tidwall/gjson"
)

type Set struct {
	expressions []string
	programs    []*vm.Program
}

func Vars(status int, responseTimeMS int64, body string) map[string]any {
	return map[string]any{
		"STATUS":        status,
		"RESPONSE_TIME": responseTimeMS,
		"BODY":          body,
		"JSON_PATH": func(path string) any {
			p := strings.TrimPrefix(strings.TrimPrefix(path, "$"), ".")
			return gjson.Get(body, p).Value()
		},
	}
}

func Compile(exprs []string) (*Set, error) {
	sampleEnv := map[string]any{
		"STATUS":        0,
		"RESPONSE_TIME": int64(0),
		"BODY":          "",
		"JSON_PATH":     func(string) any { return nil },
	}
	s := &Set{
		expressions: append([]string(nil), exprs...),
		programs:    make([]*vm.Program, 0, len(exprs)),
	}
	for _, e := range exprs {
		program, err := expr.Compile(e, expr.Env(sampleEnv), expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("compiling condition %q: %w", e, err)
		}
		s.programs = append(s.programs, program)
	}
	return s, nil
}

func (s *Set) Empty() bool {
	return len(s.programs) == 0
}

func (s *Set) Evaluate(vars map[string]any) (bool, error) {
	for i, program := range s.programs {
		out, err := expr.Run(program, vars)
		if err != nil {
			return false, fmt.Errorf("evaluating condition %q: %w", s.expressions[i], err)
		}
		passed, isBool := out.(bool)
		if !isBool {
			return false, fmt.Errorf("condition %q must evaluate to a bool, got %T", s.expressions[i], out)
		}
		if !passed {
			return false, nil
		}
	}
	return true, nil
}
