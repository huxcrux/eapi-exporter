package collector

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

var fqNameRE = regexp.MustCompile(`fqName: "([^"]+)"`)

// metricName extracts the fully-qualified metric name from a prometheus.Metric.
func metricName(t *testing.T, m prometheus.Metric) string {
	t.Helper()
	match := fqNameRE.FindStringSubmatch(m.Desc().String())
	if len(match) != 2 {
		t.Fatalf("failed to parse metric name from desc: %s", m.Desc().String())
	}
	return match[1]
}

// metricLabelsAndValue extracts labels and the gauge/counter value from a prometheus.Metric.
func metricLabelsAndValue(t *testing.T, m prometheus.Metric) (map[string]string, float64) {
	t.Helper()
	var dtoMetric dto.Metric
	if err := m.Write(&dtoMetric); err != nil {
		t.Fatalf("write metric: %v", err)
	}

	labels := make(map[string]string, len(dtoMetric.GetLabel()))
	for _, lp := range dtoMetric.GetLabel() {
		labels[lp.GetName()] = lp.GetValue()
	}

	switch {
	case dtoMetric.Gauge != nil:
		return labels, dtoMetric.Gauge.GetValue()
	case dtoMetric.Counter != nil:
		return labels, dtoMetric.Counter.GetValue()
	default:
		return labels, 0
	}
}

// collectAll drains ch into a slice of all emitted metrics.
func collectAll(ch <-chan prometheus.Metric) []prometheus.Metric {
	var out []prometheus.Metric
	for m := range ch {
		out = append(out, m)
	}
	return out
}

// renderMetricStr builds a canonical "name{k="v",...} value" string from raw parts.
// Labels are sorted alphabetically. Use this to define expected values in tests.
func renderMetricStr(name string, labels map[string]string, value float64) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var pairs []string
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf(`%s="%s"`, k, labels[k]))
	}

	labelStr := ""
	if len(pairs) > 0 {
		labelStr = "{" + strings.Join(pairs, ",") + "}"
	}
	return fmt.Sprintf("%s%s %s", name, labelStr, strconv.FormatFloat(value, 'g', -1, 64))
}

// renderMetric renders a prometheus.Metric as "name{k="v",...} value" with sorted labels.
func renderMetric(t *testing.T, m prometheus.Metric) string {
	t.Helper()
	name := metricName(t, m)
	labels, val := metricLabelsAndValue(t, m)
	return renderMetricStr(name, labels, val)
}

// assertMetrics compares the full sorted set of rendered metrics.
// Reports which metrics are missing and which are unexpected.
func assertMetrics(t *testing.T, got []prometheus.Metric, want []string) {
	t.Helper()

	gotStrs := make([]string, len(got))
	for i, m := range got {
		gotStrs[i] = renderMetric(t, m)
	}
	sort.Strings(gotStrs)

	wantSorted := make([]string, len(want))
	copy(wantSorted, want)
	sort.Strings(wantSorted)

	wantSet := make(map[string]bool, len(wantSorted))
	for _, s := range wantSorted {
		wantSet[s] = true
	}
	gotSet := make(map[string]bool, len(gotStrs))
	for _, s := range gotStrs {
		gotSet[s] = true
	}

	var missing, unexpected []string
	for _, s := range wantSorted {
		if !gotSet[s] {
			missing = append(missing, s)
		}
	}
	for _, s := range gotStrs {
		if !wantSet[s] {
			unexpected = append(unexpected, s)
		}
	}

	if len(missing) > 0 || len(unexpected) > 0 {
		t.Errorf("metric set mismatch:\n  missing:\n    %s\n  unexpected:\n    %s",
			strings.Join(missing, "\n    "), strings.Join(unexpected, "\n    "))
	}
}
