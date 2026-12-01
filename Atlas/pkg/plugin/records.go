package plugin

import (
	"context"
	"sort"
	"strings"
)

// Multi-row records in Current selections.
//
// A record property can hold several rows at once: MaintainX
// LiveOpenWorkOrders on a machine is one row per open work order. Atlas's
// node read (MATCH (n) ... RETURN n) gives only one of them, and so does an
// UNWIND over an untyped (n). Live-checked on Atlas 2.0.1 (cesmii-workshop,
// 2026-12-01): MATCH (n:CNCMachine) ... UNWIND n.LiveOpenWorkOrders returns
// every current row (CNC03: #21, #27, #30, as in MaintainX), so records are
// re-read that way, one query per type and property.

// recordLists re-reads the record properties of nodes as lists. A record
// that holds more than one row becomes []any of its rows; the returned set
// names, per instance id, the properties that did.
func (d *Datasource) recordLists(ctx context.Context, branch, domain string, nodes []map[string]any) (map[string]map[string]bool, error) {
	type key struct{ typ, prop string }
	groups := map[key][]string{}
	for _, n := range nodes {
		for k, v := range n {
			if nodeMetaKeys[k] || !isRecord(v) || !labelPattern.MatchString(k) {
				continue
			}
			kk := key{shortName(str(n["typeId"])), k}
			groups[kk] = append(groups[kk], str(n["entityId"]))
		}
	}
	if len(groups) == 0 {
		return nil, nil
	}
	rowsOf := map[string]map[string][]any{} // id -> prop -> rows
	for g, ids := range groups {
		if !labelPattern.MatchString(g.typ) {
			continue
		}
		q := "MATCH (n:`" + g.typ + "`) WHERE n.entityId IN $ids UNWIND n.`" + g.prop + "` AS r RETURN n.entityId, r"
		res, err := d.client.Query(ctx, branch, domain, q, map[string]any{"ids": ids})
		if err != nil {
			return nil, err
		}
		rows, err := decodeRows(res)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if len(row) < 2 {
				continue
			}
			if _, ok := asMap(row[1]); !ok {
				continue
			}
			id := str(row[0])
			if rowsOf[id] == nil {
				rowsOf[id] = map[string][]any{}
			}
			rowsOf[id][g.prop] = append(rowsOf[id][g.prop], row[1])
		}
	}
	multi := map[string]map[string]bool{}
	for _, n := range nodes {
		id := str(n["entityId"])
		for prop, rows := range rowsOf[id] {
			if len(rows) < 2 {
				continue
			}
			sortRecordRows(rows)
			n[prop] = rows
			if multi[id] == nil {
				multi[id] = map[string]bool{}
			}
			multi[id][prop] = true
		}
	}
	return multi, nil
}

// recordRows gives one table row per record row: an instance whose record
// property holds several rows appears once per row, with its other values
// repeated. Two multi-row records on one instance are listed one after the
// other (not combined), each row leaving the other record empty.
func recordRows(nodes []map[string]any, multi map[string]map[string]bool) []map[string]any {
	if len(multi) == 0 {
		return nodes
	}
	var out []map[string]any
	for _, n := range nodes {
		props := multi[str(n["entityId"])]
		if len(props) == 0 {
			out = append(out, n)
			continue
		}
		names := make([]string, 0, len(props))
		for p := range props {
			names = append(names, p)
		}
		sort.Strings(names)
		for _, p := range names {
			rows, _ := n[p].([]any)
			for _, r := range rows {
				row := make(map[string]any, len(n))
				for k, v := range n {
					if props[k] && k != p {
						continue
					}
					row[k] = v
				}
				row[p] = r
				out = append(out, row)
			}
		}
	}
	return out
}

// sortRecordRows orders the rows of one record by their sequential number
// (a field ending in "SequentialId", e.g. MxSequentialId) when they have one,
// so work orders read #21, #27, #30. Rows without one keep Atlas's order.
func sortRecordRows(rows []any) {
	seq := func(v any) (float64, bool) {
		m, _ := asMap(v)
		for k, x := range m {
			if strings.HasSuffix(k, "SequentialId") {
				f, ok := x.(float64)
				return f, ok
			}
		}
		return 0, false
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, okA := seq(rows[i])
		b, okB := seq(rows[j])
		return okA && okB && a < b
	})
}
