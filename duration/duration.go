// Copyright The Perses Authors
// Licensed under the Apache License, Version 2.0 (the \"License\");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an \"AS IS\" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package duration

import (
	"time"

	"github.com/prometheus/common/model"
	"github.com/prometheus/prometheus/promql/parser"
)

// MustParse parses a duration string. Panics if the string is invalid.
func MustParse(s string) model.Duration {
	d, err := model.ParseDuration(s)
	if err != nil {
		panic(err)
	}
	return d
}

// Step returns the step() duration expression.
func Step() *parser.DurationExpr {
	return &parser.DurationExpr{Op: parser.STEP}
}

// Range returns the range() duration expression.
func Range() *parser.DurationExpr {
	return &parser.DurationExpr{Op: parser.RANGE}
}

// MinOf returns min_of(lhs, rhs).
func MinOf(lhs, rhs parser.Expr) *parser.DurationExpr {
	return &parser.DurationExpr{Op: parser.MIN_OF, LHS: lhs, RHS: rhs}
}

// MaxOf returns max_of(lhs, rhs).
func MaxOf(lhs, rhs parser.Expr) *parser.DurationExpr {
	return &parser.DurationExpr{Op: parser.MAX_OF, LHS: lhs, RHS: rhs}
}

// Literal returns a duration literal such as 5m, usable as an operand of a duration expression.
func Literal(d time.Duration) *parser.NumberLiteral {
	return &parser.NumberLiteral{Val: d.Seconds(), Duration: true}
}

// Number returns a plain number, usable as an operand of a duration expression such as step() * 4.
func Number(n float64) *parser.NumberLiteral {
	return &parser.NumberLiteral{Val: n}
}

// Binary returns lhs <op> rhs where op is one of parser.ADD, SUB, MUL, DIV, MOD or POW.
func Binary(op parser.ItemType, lhs, rhs parser.Expr) *parser.DurationExpr {
	return &parser.DurationExpr{Op: op, LHS: lhs, RHS: rhs}
}

// Parenthesis returns a copy of the expression wrapped in parentheses.
func Parenthesis(expr *parser.DurationExpr) *parser.DurationExpr {
	wrapped := *expr
	wrapped.Wrapped = true
	return &wrapped
}
