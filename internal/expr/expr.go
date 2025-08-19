package expr

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hootrhino/pdlc/internal/pdl"
)

// Evaluator holds context for expression evaluation (e.g., field values)
type Evaluator struct {
	FieldValues map[string]int // Maps field names to their integer values
}

// NewEvaluator creates a new expression evaluator
func NewEvaluator() *Evaluator {
	return &Evaluator{
		FieldValues: make(map[string]int),
	}
}

// Evaluate evaluates a PDL expression and returns its integer value
func (e *Evaluator) Evaluate(expr pdl.Expr) (int, error) {
	switch node := expr.(type) {
	case *pdl.IdentExpr:
		val, ok := e.FieldValues[node.Name]
		if !ok {
			return 0, fmt.Errorf("unknown identifier: %s", node.Name)
		}
		return val, nil

	case *pdl.IntExpr:
		return node.Value, nil

	case *pdl.BinOpExpr:
		leftVal, err := e.Evaluate(node.Left)
		if err != nil {
			return 0, err
		}

		rightVal, err := e.Evaluate(node.Right)
		if err != nil {
			return 0, err
		}

		switch node.Op {
		case "+":
			return leftVal + rightVal, nil
		case "-":
			return leftVal - rightVal, nil
		case "*":
			return leftVal * rightVal, nil
		default:
			return 0, fmt.Errorf("unsupported operator: %s", node.Op)
		}

	default:
		return 0, fmt.Errorf("unsupported expression type")
	}
}

// ParseExpr parses a string expression into a pdl.Expr
func ParseExpr(input string) (pdl.Expr, error) {
	// Simplified parser implementation
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, errors.New("empty expression")
	}

	// Check if it's an integer
	if num, err := strconv.Atoi(input); err == nil {
		return &pdl.IntExpr{Value: num}, nil
	}

	// Check for binary operations
	for _, op := range []string{"+", "-", "*"} {
		parts := strings.Split(input, op)
		if len(parts) == 2 {
			left, err := ParseExpr(strings.TrimSpace(parts[0]))
			if err != nil {
				continue
			}
			right, err := ParseExpr(strings.TrimSpace(parts[1]))
			if err != nil {
				continue
			}
			return &pdl.BinOpExpr{
				Op:    op,
				Left:  left,
				Right: right,
			}, nil
		}
	}

	// Assume it's an identifier
	return &pdl.IdentExpr{Name: input}, nil
}
