package coordinator

import (
	"fmt"
	"regexp"
	"strings"
)

// AggKind identifies the aggregation requested by the query.
type AggKind int

const (
	AggUnknown AggKind = iota
	AggAvg
)

// QueryPlan is the coordinator's internal representation of a supported SQL-like query.
type QueryPlan struct {
	Agg             AggKind
	MeasureColumn   string // e.g. Battery
	StatusEquals    string // exact match against CSV Status column
}

var avgWhereStatusRE = regexp.MustCompile(
	`(?is)^\s*SELECT\s+AVG\s*\(\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*\)\s+WHERE\s+Status\s*=\s*(\S+?)\s*$`,
)

// ParseQuery parses a minimal SQL-like string into a QueryPlan.
// Supported form: SELECT AVG(Battery) WHERE Status=<value>
func ParseQuery(q string) (QueryPlan, error) {
	q = strings.TrimSpace(q)
	m := avgWhereStatusRE.FindStringSubmatch(q)
	if m == nil {
		err := fmt.Errorf("unsupported query (expected: SELECT AVG(Battery) WHERE Status=<value>)")
		return QueryPlan{}, err
	}

	col := m[1]
	status := strings.TrimSpace(m[2])
	if status == "" {
		err := fmt.Errorf("empty Status filter")
		return QueryPlan{}, err
	}

	if !strings.EqualFold(col, "Battery") {
		err := fmt.Errorf("unsupported measure column %q (only Battery for AVG)", col)
		return QueryPlan{}, err
	}

	plan := QueryPlan{
		Agg:           AggAvg,
		MeasureColumn: "Battery",
		StatusEquals:  status,
	}
	return plan, nil
}
