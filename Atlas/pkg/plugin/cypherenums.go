package plugin

import (
	"regexp"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// Enumerations on Cypher tables.
//
// A Cypher table column is just a name ("Alarm"), so the plugin cannot see
// that it holds an enumeration-bound property. It reads that from the query
// text instead: the node patterns give each variable its type
// ("(p:CNCProduction)"), and each RETURN item that is a plain property read
// ("p.AlarmCode", "p.AlarmCode.Value", optionally "AS Alarm") names the
// property. When the property is bound to an enumeration on that type, the
// column gets the same value mappings the Values and History views attach.
// Anything else (expressions, functions, CASE, untyped variables) is left as
// it is, so a query the parser does not understand behaves as before.

var (
	cypherNodePattern = regexp.MustCompile(`\(\s*([A-Za-z_]\w*)\s*:\s*` + "`?" + `([A-Za-z_][\w-]*)`)
	cypherReturnWord  = regexp.MustCompile(`(?i)\bRETURN\b`)
	cypherReturn      = regexp.MustCompile(`(?is)^RETURN\s+(?:DISTINCT\s+)?(.*)$`)
	cypherReturnEnd   = regexp.MustCompile(`(?is)\s+(?:ORDER\s+BY|SKIP|LIMIT|UNION)\b`)
	cypherReturnItem  = regexp.MustCompile("(?is)^([A-Za-z_]\\w*)\\.([A-Za-z_]\\w*)(?:\\.Value)?(?:\\s+AS\\s+(`[^`]+`|[A-Za-z_]\\w*))?$")
)

// cypherColumn is one RETURN item that reads a property of a typed variable.
type cypherColumn struct {
	Column   string // the column name the result will carry
	Variable string
	Type     string // local type name from the node pattern
	Property string // local property name
}

// cypherPropertyColumns lists the RETURN items of the last RETURN clause that
// are plain property reads of a variable with a type label.
func cypherPropertyColumns(cypher string) []cypherColumn {
	types := map[string]string{}
	for _, m := range cypherNodePattern.FindAllStringSubmatch(cypher, -1) {
		if _, seen := types[m[1]]; !seen {
			types[m[1]] = m[2]
		}
	}
	if len(types) == 0 {
		return nil
	}
	// The last RETURN is the one that shapes the result.
	idx := cypherReturnWord.FindAllStringIndex(cypher, -1)
	if len(idx) == 0 {
		return nil
	}
	m := cypherReturn.FindStringSubmatch(cypher[idx[len(idx)-1][0]:])
	if m == nil {
		return nil
	}
	clause := m[1]
	if end := cypherReturnEnd.FindStringIndex(clause); end != nil {
		clause = clause[:end[0]]
	}
	var out []cypherColumn
	for _, item := range splitTopLevel(clause) {
		item = strings.TrimSpace(item)
		m := cypherReturnItem.FindStringSubmatch(item)
		if m == nil {
			continue
		}
		t, ok := types[m[1]]
		if !ok {
			continue
		}
		col := strings.Trim(m[3], "`")
		if col == "" {
			col = item
		}
		out = append(out, cypherColumn{Column: col, Variable: m[1], Type: t, Property: m[2]})
	}
	return out
}

// splitTopLevel splits a RETURN clause on commas that are not inside
// brackets, braces, parentheses or quotes.
func splitTopLevel(s string) []string {
	var parts []string
	depth, start := 0, 0
	var quote rune
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'' || r == '`':
			quote = r
		case r == '(' || r == '[' || r == '{':
			depth++
		case r == ')' || r == ']' || r == '}':
			depth--
		case r == ',' && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// typeURIByLocal finds the entity type whose local name is name.
func (r *kindResolver) typeURIByLocal(name string) string {
	if r == nil {
		return ""
	}
	for uri := range r.types {
		if localName(uri) == name {
			return uri
		}
	}
	return ""
}

// applyCypherTableEnums puts enumeration value mappings on the columns of a
// Cypher table that return an enumeration-bound property.
func applyCypherTableEnums(frame *data.Frame, cypher string, r *kindResolver) {
	if frame == nil || r == nil || len(r.enums) == 0 {
		return
	}
	cols := cypherPropertyColumns(cypher)
	if len(cols) == 0 {
		return
	}
	byName := map[string]cypherColumn{}
	for _, c := range cols {
		byName[c.Column] = c
		byName[strings.Join(strings.Fields(c.Column), "")] = c // Atlas may echo an unaliased item without spaces
	}
	for _, fl := range frame.Fields {
		c, ok := byName[fl.Name]
		if !ok {
			c, ok = byName[strings.Join(strings.Fields(fl.Name), "")]
		}
		if !ok {
			continue
		}
		if e := r.enumInfoOf(r.typeURIByLocal(c.Type), c.Property); e != nil {
			setMappings(fl, e)
		}
	}
}
