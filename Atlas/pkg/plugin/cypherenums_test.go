package plugin

import (
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/flow-software/Timebase-Grafana/Atlas/pkg/atlas"
)

func TestCypherPropertyColumns(t *testing.T) {
	q := "MATCH (m:CNCMachine)-[]->(p:CNCProduction)\n" +
		"RETURN m.entityId AS Machine, p.AlarmCode.Value AS Alarm, p.Program AS `Part program`,\n" +
		"       p.MTBF.Value * 2 AS Double, count(p) AS n, p.State, CASE WHEN p.X = 1 THEN 'a' ELSE 'b' END AS c\n" +
		"ORDER BY Machine LIMIT 5"
	got := map[string]cypherColumn{}
	for _, c := range cypherPropertyColumns(q) {
		got[c.Column] = c
	}
	for col, want := range map[string]cypherColumn{
		"Machine":      {Variable: "m", Type: "CNCMachine", Property: "entityId"},
		"Alarm":        {Variable: "p", Type: "CNCProduction", Property: "AlarmCode"},
		"Part program": {Variable: "p", Type: "CNCProduction", Property: "Program"},
		"p.State":      {Variable: "p", Type: "CNCProduction", Property: "State"},
	} {
		g, ok := got[col]
		if !ok || g.Variable != want.Variable || g.Type != want.Type || g.Property != want.Property {
			t.Errorf("column %q: got %+v (found %v), want %+v", col, g, ok, want)
		}
	}
	for _, skipped := range []string{"Double", "n", "c"} {
		if _, ok := got[skipped]; ok {
			t.Errorf("expression column %q should not be treated as a property read", skipped)
		}
	}
	if len(cypherPropertyColumns("MATCH (n) RETURN n.State AS s")) != 0 {
		t.Error("an untyped variable has no type to look the enumeration up on")
	}
	// Only the last RETURN shapes the result.
	cols := cypherPropertyColumns("CALL { MATCH (a:Machine) RETURN a.State AS x } MATCH (b:Machine) RETURN b.Mode AS y")
	if len(cols) != 1 || cols[0].Column != "y" {
		t.Errorf("last RETURN: %+v", cols)
	}
}

func TestApplyCypherTableEnums(t *testing.T) {
	tvq := &atlas.CompoundRange{BaseCompoundURI: tvqURI, FieldEnumOverrides: map[string]string{"Value": stateEnumURI}}
	r := newKindResolver([]atlas.EntityType{
		{URI: "urn:x:Machine", Properties: []atlas.EntityProperty{{URI: "urn:x:State", CompoundRange: tvq}, {URI: "urn:x:RPM"}}},
	}, []atlas.EnumType{stateEnum()})
	frame := data.NewFrame("result",
		data.NewField("Machine", nil, []*string{}),
		data.NewField("Now", nil, []*float64{}),
		data.NewField("m.State", nil, []*float64{}),
		data.NewField("Speed", nil, []*float64{}),
	)
	applyCypherTableEnums(frame, "MATCH (m:Machine) RETURN m.entityId AS Machine, m.State.Value AS Now, m.State, m.RPM.Value AS Speed", r)
	for _, f := range frame.Fields {
		has := f.Config != nil && len(f.Config.Mappings) > 0
		want := f.Name == "Now" || f.Name == "m.State"
		if has != want {
			t.Errorf("%s: mappings %v, want %v", f.Name, has, want)
		}
	}
	// A resolver without enumerations, or a nil one, leaves the frame alone.
	applyCypherTableEnums(frame, "MATCH (m:Machine) RETURN m.State AS s", nil)
	applyCypherTableEnums(nil, "MATCH (m:Machine) RETURN m.State AS s", r)
}
