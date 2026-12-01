package plugin

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// TreeNode is one instance in the editor's browse tree. ParentID is the
// instance that contains it, by the same rule as the Atlas Instances view:
// the source of a relationship whose type is a containment type.
type TreeNode struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	Type     string `json:"type"`
	ParentID string `json:"parentId,omitempty"`
	// Live (timestamp/value/quality) properties, for picking History series.
	Live []LiveProperty `json:"live,omitempty"`
	// Static properties: plain values with no timestamp or history (a
	// person's Specialty, a machine's serial number). Offered for Current
	// selections only; Trend has nothing to draw for them.
	Static []LiveProperty `json:"static,omitempty"`
}

// staticProperties lists the plain values of a node (text, number,
// boolean) that are not live properties, sorted by name. Empty values are
// left out: an unset static property has nothing to show.
func staticProperties(m map[string]any, live []LiveProperty, declared *kindResolver) []LiveProperty {
	isLive := make(map[string]bool, len(live))
	for _, l := range live {
		isLive[l.Name] = true
	}
	typeID := str(m["typeId"])
	var out []LiveProperty
	for k, v := range m {
		if nodeMetaKeys[k] || isLive[k] || !labelPattern.MatchString(k) {
			continue
		}
		kind := scalarKind(v)
		if kind == "" {
			continue
		}
		if dk := declared.kind(typeID, k); dk != "" && dk != "record" {
			kind = dk
		}
		out = append(out, LiveProperty{Name: k, Kind: kind, Enum: declared.enumInfoOf(typeID, k)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// scalarKind is the kind of a plain value, or "" for anything else
// (null, compounds, lists).
func scalarKind(v any) string {
	switch v.(type) {
	case string:
		return "text"
	case float64, int, int64:
		return "number"
	case bool:
		return "boolean"
	}
	return ""
}

// LiveProperty is a property with stored history and the kind of its value.
type LiveProperty struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Parts of a record (kind "record"): its fields other than Timestamp,
	// with the kind of their current value, for "Edit as Cypher".
	Parts []LiveProperty `json:"parts,omitempty"`
	// Enum: the enumeration the value is bound to, with its members.
	Enum *EnumInfo `json:"enum,omitempty"`
}

// recordParts lists the plain fields of a record value, sorted by name.
func recordParts(v any) []LiveProperty {
	m, ok := asMap(v)
	if !ok {
		return nil
	}
	var out []LiveProperty
	for k, x := range m {
		if k == "Timestamp" || !labelPattern.MatchString(k) {
			continue
		}
		kind := "unknown"
		switch x.(type) {
		case float64:
			kind = "number"
		case string:
			kind = "text"
		case bool:
			kind = "boolean"
		case map[string]any, []any:
			continue
		}
		out = append(out, LiveProperty{Name: k, Kind: kind})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// instanceTree builds the containment tree for one world in four reads:
// the instance list, node labels (Cypher, because /instances has no label),
// relationship types (for isContainment) and all edges.
func (d *Datasource) instanceTree(ctx context.Context, branch, domain string) ([]TreeNode, error) {
	items, _, err := d.client.Instances(ctx, branch, domain, "", resourceListLimit)
	if err != nil {
		return nil, err
	}
	relTypes, err := d.client.RelationshipTypes(ctx, branch, domain)
	if err != nil {
		return nil, err
	}
	containment := map[string]bool{}
	for _, rt := range relTypes {
		if rt.IsContainment {
			containment[rt.URI] = true
		}
	}

	labels := map[string]string{}
	live := map[string][]LiveProperty{}
	static := map[string][]LiveProperty{}
	declared := d.kinds(ctx, branch, domain, false)
	res, err := d.client.Query(ctx, branch, domain, "MATCH (n) RETURN n", nil)
	if err != nil {
		return nil, err
	}
	rows, err := decodeRows(res)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if len(row) > 0 && isNode(row[0]) {
			m := row[0].(map[string]any)
			id := str(m["entityId"])
			if l := str(m["entityLabel"]); l != "" {
				labels[id] = l
			}
			for _, p := range liveProperties([]map[string]any{m}) {
				kind := p.Kind
				// The ontology knows the type even when the current value is empty.
				if k := declared.kind(str(m["typeId"]), p.Name); k != "" {
					kind = k
				}
				lp := LiveProperty{Name: p.Name, Kind: kind, Enum: declared.enumInfoOf(str(m["typeId"]), p.Name)}
				if kind == "record" {
					lp.Parts = recordParts(m[p.Name])
				}
				live[id] = append(live[id], lp)
			}
			static[id] = staticProperties(m, live[id], declared)
		}
	}

	// Outgoing containment edges per source.
	children := map[string][]string{}
	if len(containment) > 0 {
		res, err := d.client.Query(ctx, branch, domain, "MATCH (a)-[r]->(b) RETURN r.Source, r.Target, type(r)", nil)
		if err != nil {
			return nil, err
		}
		rows, err := decodeRows(res)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if len(row) < 3 || !containment[str(row[2])] {
				continue
			}
			src, dst := str(row[0]), str(row[1])
			children[src] = append(children[src], dst)
		}
	}

	// Like Atlas: a child belongs to the first containing source in instance
	// order, so a containment DAG still renders as a tree.
	known := make(map[string]bool, len(items))
	for _, it := range items {
		known[it.ElementID] = true
	}
	parent := map[string]string{}
	for _, it := range items {
		for _, c := range children[it.ElementID] {
			if c != it.ElementID && known[c] && parent[c] == "" {
				parent[c] = it.ElementID
			}
		}
	}
	breakCycles(parent)

	out := make([]TreeNode, len(items))
	for i, it := range items {
		out[i] = TreeNode{ID: it.ElementID, Label: labels[it.ElementID], Type: shortName(it.TypeURI), ParentID: parent[it.ElementID], Live: live[it.ElementID], Static: static[it.ElementID]}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(nodeName(out[i])) < strings.ToLower(nodeName(out[j])) })
	return out, nil
}

func nodeName(n TreeNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.ID
}

// breakCycles drops a parent link that would make an instance its own
// ancestor. Atlas validates containment as acyclic; this is a safety net so
// the editor never loops or hides an instance.
func breakCycles(parent map[string]string) {
	for id := range parent {
		seen := map[string]bool{id: true}
		for p := parent[id]; p != ""; p = parent[p] {
			if seen[p] {
				delete(parent, id)
				break
			}
			seen[p] = true
		}
	}
}

// treeCache keeps each world's tree for a minute, so reopening the browser
// or switching panels does not reread the whole model.
type treeCache struct {
	mu      sync.Mutex
	entries map[string]treeEntry
}

type treeEntry struct {
	at    time.Time
	nodes []TreeNode
}

const treeTTL = time.Minute

func (c *treeCache) get(key string, refresh bool, load func() ([]TreeNode, error)) ([]TreeNode, error) {
	c.mu.Lock()
	if e, ok := c.entries[key]; ok && !refresh && time.Since(e.at) < treeTTL {
		c.mu.Unlock()
		return e.nodes, nil
	}
	c.mu.Unlock()
	nodes, err := load()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[string]treeEntry{}
	}
	c.entries[key] = treeEntry{at: time.Now(), nodes: nodes}
	c.mu.Unlock()
	return nodes, nil
}
