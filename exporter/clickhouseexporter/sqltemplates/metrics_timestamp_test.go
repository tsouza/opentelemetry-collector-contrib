// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package sqltemplates

import (
	"strings"
	"testing"
)

func metricsTables(set MetricsCreateTableSet) map[string]string {
	return map[string]string{
		"gauge":         set.Gauge,
		"sum":           set.Sum,
		"histogram":     set.Histogram,
		"exp_histogram": set.ExpHistogram,
		"summary":       set.Summary,
	}
}

func TestMetricsCreateTables(t *testing.T) {
	cases := []struct {
		precision MetricsTimestampPrecision
		typ       string
		other     string
		orderBy   string
	}{
		{MetricsTimestampSeconds, "DateTime", "DateTime64", "ORDER BY (MetricName, Attributes, ServiceName, toUnixTimestamp(TimeUnix))"},
		{MetricsTimestampNanos, "DateTime64(9)", "TimeUnix DateTime ", "ORDER BY (MetricName, Attributes, ServiceName, toUnixTimestamp64Nano(TimeUnix))"},
	}
	for _, c := range cases {
		for name, ddl := range metricsTables(MetricsCreateTables(c.precision)) {
			if strings.Contains(ddl, "{{") {
				t.Errorf("%s/%s: unrendered template action:\n%s", c.typ, name, ddl)
			}
			for _, want := range []string{
				"StartTimeUnix " + c.typ + " CODEC",
				"    TimeUnix " + c.typ + " CODEC",
				c.orderBy,
			} {
				if !strings.Contains(ddl, want) {
					t.Errorf("%s/%s: missing %q", c.typ, name, want)
				}
			}
			if strings.Contains(ddl, "Exemplars Nested") && !strings.Contains(ddl, "TimeUnix "+c.typ+",") {
				t.Errorf("%s/%s: exemplar TimeUnix is not %s", c.typ, name, c.typ)
			}
			if strings.Contains(ddl, c.other) {
				t.Errorf("%s/%s: contains %q", c.typ, name, c.other)
			}
			if got := strings.Count(ddl, "%s"); got != 5 {
				t.Errorf("%s/%s: %d fmt verbs, want 5 (database, table, cluster, engine, TTL)", c.typ, name, got)
			}
		}
	}
}

func TestMetricsCreateTableVarsAreSeconds(t *testing.T) {
	want := MetricsCreateTables(MetricsTimestampSeconds)
	got := MetricsCreateTableSet{
		Gauge:        MetricsGaugeCreateTable,
		Sum:          MetricsSumCreateTable,
		Histogram:    MetricsHistogramCreateTable,
		ExpHistogram: MetricsExpHistogramCreateTable,
		Summary:      MetricsSummaryCreateTable,
	}
	if got != want {
		t.Error("the exported metrics CREATE TABLE templates differ from MetricsCreateTables(MetricsTimestampSeconds)")
	}
}
