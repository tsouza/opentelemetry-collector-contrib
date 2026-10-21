// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package sqltemplates // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter/sqltemplates"

import (
	_ "embed"
	"fmt"
	"strings"
	"text/template"
)

// templateFuncs provides helper functions available in all SQL templates.
var templateFuncs = template.FuncMap{
	// ident wraps a ClickHouse identifier in backticks, escaping any embedded backticks.
	"ident": func(s string) string {
		return fmt.Sprintf("%#q", strings.ReplaceAll(s, "`", "\\`"))
	},
}

// newTemplate creates a named template with the shared function map.
func newTemplate(name, text string) *template.Template {
	return template.Must(template.New(name).Funcs(templateFuncs).Parse(text))
}

// LOGS

//go:embed logs_table.sql
var LogsCreateTable string

//go:embed logs_insert.sql
var LogsInsert string

//go:embed logs_json_table.sql
var LogsJSONCreateTable string

//go:embed logs_json_insert.sql
var LogsJSONInsert string

// Parsed templates for logs (text/template).
var (
	LogsCreateTableTmpl     = newTemplate("logs_table", LogsCreateTable)
	LogsInsertTmpl          = newTemplate("logs_insert", LogsInsert)
	LogsJSONCreateTableTmpl = newTemplate("logs_json_table", LogsJSONCreateTable)
	LogsJSONInsertTmpl      = newTemplate("logs_json_insert", LogsJSONInsert)
)

// CreateTableData contains the template parameters for creating a logs table.
type CreateTableData struct {
	Database          string
	TableName         string
	ClusterString     string
	Engine            string
	TTL               string
	HasFullTextSearch bool
}

// InsertData contains the template parameters for a logs INSERT statement.
type InsertData struct {
	Database               string
	TableName              string
	FeatureColumnNames     string
	FeatureColumnPositions string
}

// TRACES

//go:embed traces_table.sql
var TracesCreateTable string

//go:embed traces_json_table.sql
var TracesJSONCreateTable string

//go:embed traces_id_ts_lookup_table.sql
var TracesCreateTsTable string

//go:embed traces_id_ts_lookup_mv.sql
var TracesCreateTsView string

//go:embed traces_insert.sql
var TracesInsert string

//go:embed traces_json_insert.sql
var TracesJSONInsert string

// Parsed templates for traces (text/template).
var (
	TracesCreateTableTmpl   = newTemplate("traces_table", TracesCreateTable)
	TracesCreateTsTableTmpl = newTemplate("traces_id_ts_lookup_table", TracesCreateTsTable)
	TracesCreateTsViewTmpl  = newTemplate("traces_id_ts_lookup_mv", TracesCreateTsView)
)

// TracesTsTableData contains the template parameters for the trace ID timestamp lookup table.
type TracesTsTableData struct {
	Database          string
	TableName         string
	ClusterString     string
	Engine            string
	TTL               string
	AggregatingEngine bool
}

// TracesTsMVData contains the template parameters for the trace ID timestamp materialized view.
type TracesTsMVData struct {
	Database        string
	ViewName        string
	TableName       string
	SourceTableName string
	ClusterString   string
}

// PROFILES

//go:embed profiles_table.sql
var ProfilesCreateTable string

//go:embed profiles_insert.sql
var ProfilesInsert string

// METRICS

// metricsSecondsTables renders the metrics CREATE TABLE templates once for
// the exported Metrics*CreateTable variables, which keep the exporter's own
// second-precision schema.
var metricsSecondsTables = MetricsCreateTables(MetricsTimestampSeconds)

//go:embed metrics_gauge_table.sql
var metricsGaugeTableTmpl string

// MetricsGaugeCreateTable is the gauge table's CREATE TABLE template with
// second-precision timestamps (see MetricsCreateTables).
var MetricsGaugeCreateTable = metricsSecondsTables.Gauge

//go:embed metrics_gauge_insert.sql
var MetricsGaugeInsert string

//go:embed metrics_exp_histogram_table.sql
var metricsExpHistogramTableTmpl string

// MetricsExpHistogramCreateTable is the exp histogram table's CREATE TABLE template with
// second-precision timestamps (see MetricsCreateTables).
var MetricsExpHistogramCreateTable = metricsSecondsTables.ExpHistogram

//go:embed metrics_exp_histogram_insert.sql
var MetricsExpHistogramInsert string

//go:embed metrics_histogram_table.sql
var metricsHistogramTableTmpl string

// MetricsHistogramCreateTable is the histogram table's CREATE TABLE template with
// second-precision timestamps (see MetricsCreateTables).
var MetricsHistogramCreateTable = metricsSecondsTables.Histogram

//go:embed metrics_histogram_insert.sql
var MetricsHistogramInsert string

//go:embed metrics_sum_table.sql
var metricsSumTableTmpl string

// MetricsSumCreateTable is the sum table's CREATE TABLE template with
// second-precision timestamps (see MetricsCreateTables).
var MetricsSumCreateTable = metricsSecondsTables.Sum

//go:embed metrics_sum_insert.sql
var MetricsSumInsert string

//go:embed metrics_summary_table.sql
var metricsSummaryTableTmpl string

// MetricsSummaryCreateTable is the summary table's CREATE TABLE template with
// second-precision timestamps (see MetricsCreateTables).
var MetricsSummaryCreateTable = metricsSecondsTables.Summary

//go:embed metrics_summary_insert.sql
var MetricsSummaryInsert string
