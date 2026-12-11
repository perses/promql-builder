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

package promqlbuilder

import (
	"testing"
	"time"

	"github.com/perses/promql-builder/duration"
	"github.com/perses/promql-builder/label"
	"github.com/perses/promql-builder/matrix"
	"github.com/perses/promql-builder/subquery"
	"github.com/perses/promql-builder/vector"
	"github.com/prometheus/prometheus/promql/parser"
	"github.com/stretchr/testify/assert"
)

func TestPromQLBuilder(t *testing.T) {
	testSuite := []struct {
		name         string
		expected     string
		expr         parser.Expr
		skipValidate bool
	}{
		{
			name:     "simple instant vector",
			expected: "foo",
			expr:     vector.New(vector.WithMetricName("foo")),
		},
		{
			name:     "instant vector with label",
			expected: `foo{namespace="monitoring",podName=~"prom-.+"}`,
			expr: vector.New(
				vector.WithMetricName("foo"),
				vector.WithLabelMatchers(
					label.New("namespace").Equal("monitoring"),
					label.New("podName").EqualRegexp("prom-.+"),
				),
			),
		},
		{
			name:     "range vector",
			expected: "foo[5d]",
			expr: matrix.New(
				vector.New(vector.WithMetricName("foo")),
				matrix.WithRangeAsString("5d"),
			),
		},
		{
			name:     "range vector with variable",
			expected: "foo[$__rate_interval]",
			expr: matrix.New(
				vector.New(vector.WithMetricName("foo")),
				matrix.WithRangeAsVariable("$__rate_interval"),
			),
		},
		{
			name:     "rate function",
			expected: "rate(foo[5d])",
			expr: Rate(
				matrix.New(
					vector.New(vector.WithMetricName("foo")),
					matrix.WithRangeAsString("5d"),
				),
			),
		},
		{
			name:     "binary opt",
			expected: "vector(234) + vector(123)",
			expr: Add(
				Vector(234),
				Vector(123),
			),
		},
		{
			name:     "binary opt with ignoring and group left",
			expected: "sum by (namespace) (rate(foo[$__rate_interval])) - ignoring (podName) group_left (namespace) perses_info",
			expr: Sub(
				Sum(
					Rate(
						matrix.New(
							vector.New(vector.WithMetricName("foo")),
							matrix.WithRangeAsVariable("$__rate_interval"),
						),
					),
				).By("namespace"),
				vector.New(vector.WithMetricName("perses_info")),
			).Ignoring("podName").GroupLeft("namespace"),
		},
		{
			name:         "custom function",
			skipValidate: true,
			expected:     "xincrease(metric[1m])",
			expr: NewFunction("xincrease",
				matrix.New(
					vector.New(vector.WithMetricName("metric")),
					matrix.WithRange(time.Minute),
				),
			),
		},
		{
			name:     "count values with label",
			expected: "count_values(\"config_hash\", alertmanager_config_hash)",
			expr:     CountValues("config_hash", vector.New(vector.WithMetricName("alertmanager_config_hash"))),
		},
		{
			name:         "parenthesis",
			skipValidate: true,
			expected:     "(time() - foo[5d]) / 100",
			expr: Div(
				Parenthesis(
					Sub(
						Time(),
						matrix.New(
							vector.New(
								vector.WithMetricName("foo")),
							matrix.WithRangeAsString("5d"),
						)),
				),
				NewNumber(100),
			),
		},
		{
			name:     "histogram quantiles",
			expected: `histogram_quantiles(rate(foo[5m]), "quantile", 0.5, 0.9, 0.99)`,
			expr: HistogramQuantiles(
				Rate(
					matrix.New(
						vector.New(vector.WithMetricName("foo")),
						matrix.WithRangeAsString("5m"),
					),
				),
				"quantile",
				0.5, 0.9, 0.99,
			),
		},
		{
			name:     "histogram quantiles single",
			expected: `histogram_quantiles(foo, "le", 0.95)`,
			expr: HistogramQuantiles(
				vector.New(vector.WithMetricName("foo")),
				"le",
				0.95,
			),
		},
		{
			name:     "day_of_month function",
			expected: `day_of_month(foo)`,
			expr:     DaysOfMonth(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "day_of_week function",
			expected: `day_of_week(foo)`,
			expr:     DaysOfWeek(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "day_of_year function",
			expected: `day_of_year(foo)`,
			expr:     DaysOfYear(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "days_in_month function",
			expected: `days_in_month(foo)`,
			expr:     DaysInMonth(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "first_over_time function",
			expected: `first_over_time(foo[5m])`,
			expr:     FirstOverTime(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "integral function",
			expected: `integral(foo[5m])`,
			expr:     Integral(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "integral function with scalar",
			expected: `integral(foo[5m], 2)`,
			expr:     Integral(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m")), NewNumber(2)),
		},
		{
			name:     "start_timestamp function",
			expected: `start_timestamp(foo)`,
			expr:     StartTimestamp(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "ts_of_first_over_time function",
			expected: `ts_of_first_over_time(foo[5m])`,
			expr:     TsOfFirstOverTime(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "ts_of_last_over_time function",
			expected: `ts_of_last_over_time(foo[5m])`,
			expr:     TsOfLastOverTime(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "ts_of_max_over_time function",
			expected: `ts_of_max_over_time(foo[5m])`,
			expr:     TsOfMaxOverTime(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "ts_of_min_over_time function",
			expected: `ts_of_min_over_time(foo[5m])`,
			expr:     TsOfMinOverTime(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "unary minus",
			expected: `-foo`,
			expr:     Negate(vector.New(vector.WithMetricName("foo"))),
		},
		{
			name:     "unary minus of binary expression",
			expected: `-(foo + bar)`,
			expr:     Negate(Add(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar")))),
		},
		{
			name:     "range as parenthesized expression",
			expected: `rate(foo[(step() + 1m) * 2])`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeExpr(duration.Binary(parser.MUL, duration.Parenthesis(duration.Binary(parser.ADD, duration.Step(), duration.Literal(time.Minute))), duration.Number(2))))),
		},
		{
			name:     "bitand",
			expected: `foo bitand bar`,
			expr:     BitAnd(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar"))),
		},
		{
			name:     "bitor",
			expected: `foo bitor bar`,
			expr:     BitOr(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar"))),
		},
		{
			name:     "bitxor",
			expected: `foo bitxor bar`,
			expr:     BitXor(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar"))),
		},
		{
			name:     "binary opt with fill",
			expected: `foo + on (a) fill (0) bar`,
			expr:     Add(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar"))).On("a").Fill(0),
		},
		{
			name:     "binary opt with fill_left",
			expected: `foo + on (a) fill_left (1) bar`,
			expr:     Add(vector.New(vector.WithMetricName("foo")), vector.New(vector.WithMetricName("bar"))).On("a").FillLHS(1),
		},
		{
			name:     "instant vector with offset",
			expected: `foo offset 1m`,
			expr:     vector.New(vector.WithMetricName("foo"), vector.WithOffsetAsString("1m")),
		},
		{
			name:     "subquery with offset",
			expected: `foo[1m:10s] offset 1m`,
			expr:     subquery.New(subquery.WithExpr(vector.New(vector.WithMetricName("foo"))), subquery.WithRangeAndStep(time.Minute, 10*time.Second), subquery.WithOffsetAsString("1m")),
		},
		{
			name:     "smoothed instant vector",
			expected: `foo smoothed`,
			expr:     vector.New(vector.WithMetricName("foo"), vector.WithSmoothed()),
		},
		{
			name:     "anchored instant vector",
			expected: `foo anchored`,
			expr:     vector.New(vector.WithMetricName("foo"), vector.WithAnchored()),
		},
		{
			name:     "smoothed range vector",
			expected: `rate(foo[5m] smoothed)`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo"), vector.WithSmoothed()), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "anchored range vector with offset",
			expected: `rate(foo[5m] anchored offset 1m)`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo"), vector.WithAnchored(), vector.WithOffsetAsString("1m")), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "range as step()",
			expected: `rate(foo[step()])`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeExpr(duration.Step()))),
		},
		{
			name:     "range as max_of",
			expected: `rate(foo[max_of(1m, step() * 4)])`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo")), matrix.WithRangeExpr(duration.MaxOf(duration.Literal(time.Minute), duration.Binary(parser.MUL, duration.Step(), duration.Number(4)))))),
		},
		{
			name:     "instant vector with offset expression",
			expected: `foo offset step()`,
			expr:     vector.New(vector.WithMetricName("foo"), vector.WithOffsetExpr(duration.Step())),
		},
		{
			name:     "range vector with offset expression",
			expected: `rate(foo[5m] offset step())`,
			expr:     Rate(matrix.New(vector.New(vector.WithMetricName("foo"), vector.WithOffsetExpr(duration.Step())), matrix.WithRangeAsString("5m"))),
		},
		{
			name:     "subquery with range and step expressions",
			expected: `foo[range():step()]`,
			expr:     subquery.New(subquery.WithExpr(vector.New(vector.WithMetricName("foo"))), subquery.WithRangeExpr(duration.Range()), subquery.WithStepExpr(duration.Step())),
		},
	}
	for _, test := range testSuite {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.expr.String())
			if !test.skipValidate {
				assert.NoError(t, Validate(test.expr))
			}
		})
	}
}

// Validate enables experimental functions, so it cannot catch a stable function
// that is misnamed. This parses with the default parser, as a stock Prometheus would.
func TestDayFunctionsParseWithoutExperimental(t *testing.T) {
	p := parser.NewParser(parser.Options{})
	foo := vector.New(vector.WithMetricName("foo"))
	for _, e := range []parser.Expr{DaysOfMonth(foo), DaysOfWeek(foo), DaysOfYear(foo), DaysInMonth(foo)} {
		_, err := p.ParseExpr(e.String())
		assert.NoError(t, err)
	}
}

func TestDeepCopyKeepsModifiersAndDurationExpressions(t *testing.T) {
	exprs := []parser.Expr{
		Rate(matrix.New(
			vector.New(vector.WithMetricName("foo"), vector.WithAnchored(), vector.WithOffsetExpr(duration.Step())),
			matrix.WithRangeExpr(duration.MaxOf(duration.Literal(time.Minute), duration.Step())),
		)),
		vector.New(vector.WithMetricName("foo"), vector.WithSmoothed()),
		subquery.New(
			subquery.WithExpr(vector.New(vector.WithMetricName("foo"))),
			subquery.WithRangeExpr(duration.Range()),
			subquery.WithStepExpr(duration.Step()),
			subquery.WithOffsetExpr(duration.Step()),
		),
	}
	for _, e := range exprs {
		assert.Equal(t, e.String(), DeepCopyExpr(e).String())
	}
}

func TestPretty(t *testing.T) {
	testSuite := []struct {
		name     string
		expected string
		expr     parser.Expr
	}{
		{
			name:     "range vector",
			expected: "foo[5d]",
			expr: matrix.New(
				vector.New(vector.WithMetricName("foo")),
				matrix.WithRangeAsString("5d"),
			),
		},
		{
			name:     "range vector with variable",
			expected: "foo[$__rate_interval]",
			expr: matrix.New(
				vector.New(vector.WithMetricName("foo")),
				matrix.WithRangeAsVariable("$__rate_interval"),
			),
		},
		{
			name: "long promql expression with range vector and binary op",
			expected: `    sum by (namespace, job, code) (
      rate(
        http_requests_total{code=~"5..",handler="query",job=~"thanos-query-example-query",namespace="thanos-operator-system"}[5m]
      )
    )
  / ignoring (code) group_left ()
    sum by (namespace, job) (
      rate(
        http_requests_total{handler="query",job=~"thanos-query-example-query",namespace="thanos-operator-system"}[5m]
      )
    )
*
  100`,
			expr: Mul(
				Div(
					Sum(
						Rate(
							matrix.New(
								vector.New(
									vector.WithMetricName("http_requests_total"),
									vector.WithLabelMatchers(
										label.New("code").EqualRegexp("5.."),
										label.New("handler").Equal("query"),
										label.New("job").EqualRegexp("thanos-query-example-query"),
										label.New("namespace").Equal("thanos-operator-system"),
									),
								),
								matrix.WithRangeAsString("5m"),
							),
						),
					).By("namespace", "job", "code"),
					Sum(
						Rate(
							matrix.New(
								vector.New(
									vector.WithMetricName("http_requests_total"),
									vector.WithLabelMatchers(
										label.New("handler").Equal("query"),
										label.New("job").EqualRegexp("thanos-query-example-query"),
										label.New("namespace").Equal("thanos-operator-system"),
									),
								),
								matrix.WithRangeAsString("5m"),
							),
						),
					).By("namespace", "job"),
				).Ignoring("code").GroupLeft(),
				&parser.NumberLiteral{Val: 100},
			),
		},
		{
			name: "long promql expression with range vector and binary op and matrix variable",
			expected: `    sum by (namespace, job, code) (
      rate(
        http_requests_total{code=~"5..",handler="query",job=~"thanos-query-example-query",namespace="thanos-operator-system"}[$__rate_interval]
      )
    )
  / ignoring (code) group_left ()
    sum by (namespace, job) (
      rate(
        http_requests_total{handler="query",job=~"thanos-query-example-query",namespace="thanos-operator-system"}[$__rate_interval]
      )
    )
*
  100`,
			expr: Mul(
				Div(
					Sum(
						Rate(
							matrix.New(
								vector.New(
									vector.WithMetricName("http_requests_total"),
									vector.WithLabelMatchers(
										label.New("code").EqualRegexp("5.."),
										label.New("handler").Equal("query"),
										label.New("job").EqualRegexp("thanos-query-example-query"),
										label.New("namespace").Equal("thanos-operator-system"),
									),
								),
								matrix.WithRangeAsVariable("$__rate_interval"),
							),
						),
					).By("namespace", "job", "code"),
					Sum(
						Rate(
							matrix.New(
								vector.New(
									vector.WithMetricName("http_requests_total"),
									vector.WithLabelMatchers(
										label.New("handler").Equal("query"),
										label.New("job").EqualRegexp("thanos-query-example-query"),
										label.New("namespace").Equal("thanos-operator-system"),
									),
								),
								matrix.WithRangeAsVariable("$__rate_interval"),
							),
						),
					).By("namespace", "job"),
				).Ignoring("code").GroupLeft(),
				&parser.NumberLiteral{Val: 100},
			),
		},
		{
			name: "parenthesis with range vector",
			expected: `  (
      time()
    -
      thanos_objstore_last_successful_upload_time{job=~"thanos-compactor",namespace="thanos-operator-system"}[5d]
  )
/
  100`,
			expr: Div(
				Parenthesis(
					Sub(
						Time(),
						matrix.New(
							vector.New(
								vector.WithMetricName("thanos_objstore_last_successful_upload_time"),
								vector.WithLabelMatchers(
									label.New("job").EqualRegexp("thanos-compactor"),
									label.New("namespace").Equal("thanos-operator-system"),
								),
							),
							matrix.WithRangeAsString("5d"),
						),
					),
				),
				NewNumber(100),
			),
		},
	}
	for _, test := range testSuite {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.expr.Pretty(0))
		})
	}
}
