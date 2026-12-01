package plugin

import (
	"strings"
	"testing"

	"github.com/flow-software/Timebase-Grafana/Atlas/pkg/atlas"
)

func TestStaticProperties(t *testing.T) {
	node := map[string]any{
		"entityId": "person-maria", "typeId": "urn:x:Technician", "entityLabel": "Maria",
		"Specialty": "Electrical", "PersonId": "1558074", "Shift": nil, "Rate": 12.5, "Active": true,
		"LiveUser":  map[string]any{"Timestamp": "2026-11-27T06:22:05Z", "MxUserId": 1558074.0},
		"Temp":      map[string]any{"Timestamp": "2026-11-27T06:22:05Z", "Value": 21.0, "Quality": 192.0},
		"Tags":      []any{"a"},
		"bad-name!": "x",
	}
	live := []LiveProperty{{Name: "LiveUser", Kind: "record"}, {Name: "Temp", Kind: "number"}}
	got := staticProperties(node, live, nil)
	var names []string
	for _, p := range got {
		names = append(names, p.Name+":"+p.Kind)
	}
	if s := strings.Join(names, " "); s != "Active:boolean PersonId:text Rate:number Specialty:text" {
		t.Fatalf("static properties %q", s)
	}
}

func TestStaticPropertiesUseDeclaredKindAndEnum(t *testing.T) {
	r := newKindResolver([]atlas.EntityType{{URI: "urn:x:Machine", Properties: []atlas.EntityProperty{
		{URI: "urn:x:Mode", Range: "http://www.w3.org/2001/XMLSchema#long", EnumType: stateEnumURI},
	}}}, []atlas.EnumType{stateEnum()})
	got := staticProperties(map[string]any{"entityId": "m", "typeId": "urn:x:Machine", "Mode": 2.0}, nil, r)
	if len(got) != 1 || got[0].Enum == nil {
		t.Fatalf("Mode should carry its enumeration: %+v", got)
	}
}

func TestRecordRowsOnePerRow(t *testing.T) {
	wo := func(n float64) map[string]any {
		return map[string]any{"Timestamp": "2026-11-27T08:26:20Z", "MxSequentialId": n, "MxTitle": "wo"}
	}
	rows := []any{wo(30), wo(21), wo(27)}
	sortRecordRows(rows)
	var order []float64
	for _, r := range rows {
		order = append(order, r.(map[string]any)["MxSequentialId"].(float64))
	}
	if order[0] != 21 || order[1] != 27 || order[2] != 30 {
		t.Fatalf("rows not in sequential order: %v", order)
	}
	nodes := []map[string]any{
		{"entityId": "CNC03", "typeId": "urn:x:CNCMachine", "LiveAsset": map[string]any{"Timestamp": "t", "MxAssetName": "CNC03"},
			"LiveOpenWorkOrders": rows, "Other": []any{wo(1), wo(2)}},
		{"entityId": "CNC01", "typeId": "urn:x:CNCMachine", "LiveOpenWorkOrders": wo(25)},
	}
	multi := map[string]map[string]bool{"CNC03": {"LiveOpenWorkOrders": true, "Other": true}}
	out := recordRows(nodes, multi)
	// CNC03: 3 open work orders + 2 "Other" rows, listed one after the other; CNC01 unchanged.
	if len(out) != 6 {
		t.Fatalf("got %d rows, want 6", len(out))
	}
	first := out[0]
	if _, ok := first["LiveOpenWorkOrders"].(map[string]any); !ok || first["LiveAsset"] == nil {
		t.Fatalf("a row carries one work order and the instance's other values: %+v", first)
	}
	if _, has := first["Other"]; has {
		t.Fatal("a work-order row must not also carry the other multi-row record")
	}
	if out[5]["entityId"] != "CNC01" {
		t.Fatalf("single-row instance kept as is: %+v", out[5])
	}
	if got := recordRows(nodes, nil); len(got) != 2 {
		t.Fatal("no multi-row records: nodes unchanged")
	}
}
