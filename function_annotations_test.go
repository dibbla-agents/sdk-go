package sdk

import (
	"encoding/json"
	"testing"
)

type annIn struct {
	Key string `json:"key"`
}

// definitionJSON is the function exactly as it goes on the wire in
// response_list_functions.
func definitionJSON(t *testing.T, fb FunctionBuilder) map[string]any {
	t.Helper()
	raw, err := json.Marshal(fb.Build(nil).GetFunctionDefinition())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAnnotationsOmittedWhenNothingDeclared(t *testing.T) {
	for name, fb := range map[string]FunctionBuilder{
		"function": NewFunction[annIn, annIn]("f", "1.0.0", "d"),
		"simple":   NewSimpleFunction[annIn, annIn]("f", "1.0.0", "d").WithHandler(func(in annIn) (annIn, error) { return in, nil }),
	} {
		if _, ok := definitionJSON(t, fb)["annotations"]; ok {
			t.Errorf("%s: a function that declares nothing must register without annotations", name)
		}
	}
}

func TestAnnotationsCarryOnlyWhatWasDeclared(t *testing.T) {
	cases := []struct {
		name string
		fb   FunctionBuilder
		want map[string]any
	}{
		{"read", NewSimpleFunction[annIn, annIn]("lookup", "1.0.0", "d").WithReadOnly(true).WithOrgOnly(true),
			map[string]any{"read_only": true, "org_only": true}},
		{"idempotent", NewFunction[annIn, annIn]("upsert", "1.0.0", "d").WithIdempotent(true).WithDestructive(false).WithOrgOnly(true),
			map[string]any{"idempotent": true, "destructive": false, "org_only": true}},
		{"destructive", NewSimpleFunction[annIn, annIn]("purge", "1.0.0", "d").WithDestructive(true),
			map[string]any{"destructive": true}},
		{"confirm", NewSimpleFunction[annIn, annIn]("send", "1.0.0", "d").WithConfirm(true).WithDestructive(false),
			map[string]any{"confirm": true, "destructive": false}},
		{"confirm only", NewFunction[annIn, annIn]("send", "1.0.0", "d").WithConfirm(true),
			map[string]any{"confirm": true}},
	}
	for _, c := range cases {
		got, ok := definitionJSON(t, c.fb)["annotations"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no annotations object", c.name)
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("%s: %s = %v, want %v", c.name, k, got[k], v)
			}
		}
	}
}
