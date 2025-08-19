package expr

import (
	"testing"

	"github.com/hootrhino/pdlc/internal/pdl"
)

func TestEvaluateExpressions(t *testing.T) {
	evaluator := NewEvaluator()
	evaluator.FieldValues = map[string]int{
		"count": 5,
		"size":  10,
	}

	tests := []struct {
		name     string
		expr     pdl.Expr
		expected int
		wantErr  bool
	}{
		{
			name:     "integer literal",
			expr:     &pdl.IntExpr{Value: 42},
			expected: 42,
			wantErr:  false,
		},
		{
			name:     "identifier",
			expr:     &pdl.IdentExpr{Name: "count"},
			expected: 5,
			wantErr:  false,
		},
		{
			name:     "addition",
			expr:     &pdl.BinOpExpr{Op: "+", Left: &pdl.IdentExpr{Name: "count"}, Right: &pdl.IntExpr{Value: 3}},
			expected: 8,
			wantErr:  false,
		},
		{
			name:     "multiplication",
			expr:     &pdl.BinOpExpr{Op: "*", Left: &pdl.IdentExpr{Name: "count"}, Right: &pdl.IdentExpr{Name: "size"}},
			expected: 50,
			wantErr:  false,
		},
		{
			name:     "unknown identifier",
			expr:     &pdl.IdentExpr{Name: "unknown"},
			expected: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(tt.expr)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Evaluate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Evaluate() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

func TestParseExpr(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "parse integer",
			input:   "42",
			wantErr: false,
		},
		{
			name:    "parse identifier",
			input:   "fieldName",
			wantErr: false,
		},
		{
			name:    "parse addition",
			input:   "a + b",
			wantErr: false,
		},
		{
			name:    "parse complex expression",
			input:   "a + 5 * b",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseExpr(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseExpr() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
