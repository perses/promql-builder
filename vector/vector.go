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

package vector

import (
	"time"

	"github.com/perses/promql-builder/duration"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/promql/parser"
)

type Option func(vector *Builder)

type Builder parser.VectorSelector

func New(options ...Option) *parser.VectorSelector {
	b := &Builder{}
	for _, opt := range options {
		opt(b)
	}
	return (*parser.VectorSelector)(b)
}

func WithMetricName(name string) Option {
	return func(vector *Builder) {
		vector.Name = name
	}
}

func WithLabelMatchers(matchers ...*labels.Matcher) Option {
	return func(vector *Builder) {
		vector.LabelMatchers = matchers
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

// WithSmoothed adds the smoothed modifier. It is mutually exclusive with anchored.
func WithSmoothed() Option {
	return func(vector *Builder) {
		vector.Smoothed = true
		vector.Anchored = false
	}
}

// WithAnchored adds the anchored modifier. It is mutually exclusive with smoothed.
func WithAnchored() Option {
	return func(vector *Builder) {
		vector.Anchored = true
		vector.Smoothed = false
	}
}

// WithOffsetExpr sets the offset as a duration expression, e.g. duration.Step().
func WithOffsetExpr(expr *parser.DurationExpr) Option {
	return func(vector *Builder) {
		vector.OriginalOffsetExpr = expr
	}
}
