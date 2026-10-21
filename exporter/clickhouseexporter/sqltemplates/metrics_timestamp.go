// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package sqltemplates // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter/sqltemplates"

import (
	"strings"
	"text/template"
)

// MetricsTimestampPrecision selects the physical type of the metrics tables'
// timestamp columns: TimeUnix, StartTimeUnix and the Nested
// Exemplars.TimeUnix.
type MetricsTimestampPrecision uint8

const (
	// MetricsTimestampSeconds types the timestamp columns DateTime, the
	// exporter's own metrics schema.
	MetricsTimestampSeconds MetricsTimestampPrecision = iota
	// MetricsTimestampNanos types the timestamp columns DateTime64(9).
	MetricsTimestampNanos
)

// metricsTimestampData is the text/template data a metrics CREATE TABLE
// template renders its timestamp columns and sorting key from. The
// templates keep their fmt verbs (database, table, cluster, engine, TTL), so
// a rendered template is consumed with fmt.Sprintf exactly as before.
type metricsTimestampData struct {
	// TimestampType is the ClickHouse type of every timestamp column.
	TimestampType string
	// TimestampSortKey is the sorting key's trailing time element, after
	// the (MetricName, Attributes, ServiceName) prefix every metrics table
	// shares.
	TimestampSortKey string
}

func (p MetricsTimestampPrecision) templateData() metricsTimestampData {
	if p == MetricsTimestampNanos {
		return metricsTimestampData{TimestampType: "DateTime64(9)", TimestampSortKey: "toUnixTimestamp64Nano(TimeUnix)"}
	}
	return metricsTimestampData{TimestampType: "DateTime", TimestampSortKey: "toUnixTimestamp(TimeUnix)"}
}

// MetricsCreateTableSet is the CREATE TABLE template of every metrics table
// for one MetricsTimestampPrecision. Each is a fmt template taking the
// database, the table name, the ON CLUSTER clause, the engine and the TTL
// clause, in that order.
type MetricsCreateTableSet struct {
	Gauge        string
	Sum          string
	Histogram    string
	ExpHistogram string
	Summary      string
}

// MetricsCreateTables renders the metrics CREATE TABLE templates for p.
func MetricsCreateTables(p MetricsTimestampPrecision) MetricsCreateTableSet {
	data := p.templateData()
	return MetricsCreateTableSet{
		Gauge:        renderMetricsTable("metrics_gauge_table", metricsGaugeTableTmpl, data),
		Sum:          renderMetricsTable("metrics_sum_table", metricsSumTableTmpl, data),
		Histogram:    renderMetricsTable("metrics_histogram_table", metricsHistogramTableTmpl, data),
		ExpHistogram: renderMetricsTable("metrics_exp_histogram_table", metricsExpHistogramTableTmpl, data),
		Summary:      renderMetricsTable("metrics_summary_table", metricsSummaryTableTmpl, data),
	}
}

// renderMetricsTable executes one embedded metrics template. The templates
// are fixed at build time, so a failure is a programming error.
func renderMetricsTable(name, text string, data metricsTimestampData) string {
	var b strings.Builder
	if err := template.Must(template.New(name).Option("missingkey=error").Parse(text)).Execute(&b, data); err != nil {
		panic("sqltemplates: render " + name + ": " + err.Error())
	}
	return b.String()
}
