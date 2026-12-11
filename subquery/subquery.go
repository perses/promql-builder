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

package subquery

import (
	"time"

	"github.com/perses/promql-builder/duration"
	"github.com/prometheus/prometheus/promql/parser"
)

type Builder parser.SubqueryExpr

type Option func(subquery *Builder)

func New(options ...Option) *parser.SubqueryExpr {
	b := &Builder{}
	for _, opt := range options {
		opt(b)
	}
	return (*parser.SubqueryExpr)(b)
}

func WithExpr(expr parser.Expr) Option {
	return func(subquery *Builder) {
		subquery.Expr = expr
	}
}

func WithRangeAsString(d string) Option {
	return func(subquery *Builder) {
		subquery.Range = time.Duration(duration.MustParse(d))
	}
}

func WithRange(duration time.Duration) Option {
	return func(subquery *Builder) {
		subquery.Range = duration
	}
}

func WithRangeAndStep(duration time.Duration, step time.Duration) Option {
	return func(subquery *Builder) {
		subquery.Range = duration
		subquery.Step = step
	}
}

func WithOffset(duration time.Duration) Option {
	return func(vector *Builder) {
		vector.OriginalOffset = duration
		vector.Offset = duration
	}
}

func WithOffsetAsString(d string) Option {
	return func(vector *Builder) {
		vector.OriginalOffset = time.Duration(duration.MustParse(d))
		vector.Offset = vector.OriginalOffset
	}
}

func WithAtStart() Option {
	return func(vector *Builder) {
		vector.StartOrEnd = parser.START
	}
}

func WithAtEnd() Option {
	return func(vector *Builder) {
		vector.StartOrEnd = parser.END
	}
}

func WithAtSpecificTimeStamp(timestamp int64) Option {
	return func(vector *Builder) {
		vector.Timestamp = &timestamp
	}
}

func WithRangeExpr(expr *parser.DurationExpr) Option {
	return func(subquery *Builder) {
		subquery.RangeExpr = expr
	}
}

func WithStepExpr(expr *parser.DurationExpr) Option {
	return func(subquery *Builder) {
		subquery.StepExpr = expr
	}
}

func WithOffsetExpr(expr *parser.DurationExpr) Option {
	return func(subquery *Builder) {
		subquery.OriginalOffsetExpr = expr
	}
}
