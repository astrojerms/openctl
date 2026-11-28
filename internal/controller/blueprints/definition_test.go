package blueprints

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/openctl/openctl/internal/templates"
	"github.com/openctl/openctl/pkg/protocol"
)

func document(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func baseDefinition(t *testing.T) map[string]any {
	return document(t, `{"parameters":[{"name":"name","type":"string","required":true},{"name":"count","type":"int","default":2},{"name":"enabled","type":"bool","default":false},{"name":"input","type":"object","required":true}],"steps":[{"id":"vm","title":"VM","resource":{"apiVersion":"fake.openctl.io/v1","kind":"FakeKind","metadata":{"name":{"$param":"name"},"labels":{"team":"home"},"annotations":{"note":"raw"}},"spec":{"count":{"$param":"count"},"enabled":{"$param":"enabled"},"input":{"$param":"input"},"reference":{"$ref":{"apiVersion":"fake.openctl.io/v1","kind":"FakeKind","name":"upstream","field":"status.ip"}}}}}]}`)
}
func TestRenderPreservesTypedMarkersAndMetadata(t *testing.T) {
	def := baseDefinition(t)
	raw, _ := json.Marshal(def)
	secret := map[string]any{"$secret": map[string]any{"file": "unread-secret"}}
	values, steps, err := Render(def, map[string]any{"name": "one", "input": secret}, nil)
	if err != nil {
		t.Fatal(err)
	}
	step := steps[0]
	if step.Resource.Metadata.Name != "one" || step.Resource.Spec["count"] != float64(2) || step.Resource.Spec["enabled"] != false || !reflect.DeepEqual(step.Resource.Spec["input"], secret) || step.Resource.Metadata.Annotations["note"] != "raw" || !step.CreateOnly {
		t.Fatalf("lost raw typed intent: %+v", step)
	}
	if values["count"] != float64(2) || len(step.IntentRevision) != 32 {
		t.Fatal("missing default or opaque intent token")
	}
	_, again, err := Render(def, map[string]any{"name": "one", "input": secret}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if again[0].IntentRevision == step.IntentRevision {
		t.Fatal("intent revision is derived from content")
	}
	after, _ := json.Marshal(def)
	if string(raw) != string(after) {
		t.Fatal("render mutated definition")
	}
}
func TestDefinitionRejectsMalformedMarkersAndParameters(t *testing.T) {
	cases := []struct {
		name   string
		change func(map[string]any)
		params map[string]any
	}{
		{"missing", func(map[string]any) {}, map[string]any{}},
		{"unknown", func(map[string]any) {}, map[string]any{"name": "x", "input": map[string]any{}, "other": true}},
		{"fraction", func(map[string]any) {}, map[string]any{"name": "x", "input": map[string]any{}, "count": 1.5}},
		{"wrong-bool", func(map[string]any) {}, map[string]any{"name": "x", "input": map[string]any{}, "enabled": "false"}},
		{"malformed", func(d map[string]any) {
			d["steps"].([]any)[0].(map[string]any)["resource"].(map[string]any)["spec"].(map[string]any)["count"] = map[string]any{"$param": "count", "extra": true}
		}, nil},
		{"unknown-marker", func(d map[string]any) {
			d["steps"].([]any)[0].(map[string]any)["resource"].(map[string]any)["spec"].(map[string]any)["count"] = map[string]any{"$param": "absent"}
		}, nil},
		{"duplicate-id", func(d map[string]any) { steps := d["steps"].([]any); d["steps"] = append(steps, steps[0]) }, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			d := baseDefinition(t)
			tt.change(d)
			if _, _, err := Render(d, tt.params, nil); err == nil {
				t.Fatal("invalid definition/parameters accepted")
			}
		})
	}
}
func TestRenderRejectsDuplicateTargetsAfterSubstitution(t *testing.T) {
	def := document(t, `{"parameters":[{"name":"target","type":"string"}],"steps":[{"id":"one","resource":{"apiVersion":"fake/v1","kind":"Thing","metadata":{"name":{"$param":"target"}}}},{"id":"two","resource":{"apiVersion":"fake/v1","kind":"Thing","metadata":{"name":{"$param":"target"}}}}]}`)
	if _, err := Parse(def, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Render(def, map[string]any{"target": "same"}, nil); err == nil {
		t.Fatal("duplicate rendered targets accepted")
	}
}
func TestTemplateUsesExistingRegistryAndObjectIsNotExpression(t *testing.T) {
	calls := 0
	registry := templates.NewRegistry(&templates.Template{Name: "native", Parameters: []templates.ParamDef{{Name: "name", Type: "string", Required: true}}, Render: func(params map[string]any) (*protocol.Resource, error) {
		calls++
		return &protocol.Resource{APIVersion: "fake/v1", Kind: "Thing", Metadata: protocol.ResourceMetadata{Name: params["name"].(string)}}, nil
	}})
	def := document(t, `{"parameters":[{"name":"name","type":"string","enum":["chosen"],"default":"chosen"}],"steps":[{"id":"native","createOnly":false,"template":"native","params":{"name":{"$param":"name"}}}]}`)
	if _, err := Parse(def, registry); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("save rendered template")
	}
	_, steps, err := Render(def, nil, registry)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || steps[0].Resource.Metadata.Name != "chosen" || steps[0].CreateOnly {
		t.Fatal("template registry or update intent lost")
	}
	if _, _, err := Render(def, map[string]any{"name": "not-enum"}, registry); err == nil {
		t.Fatal("enum not enforced")
	}
}
func TestDefinitionBoundsAndNoInterpolation(t *testing.T) {
	d := baseDefinition(t)
	nested := map[string]any{}
	current := nested
	for range 35 {
		next := map[string]any{}
		current["next"] = next
		current = next
	}
	d["extra"] = nested
	if _, err := Parse(d, nil); err == nil {
		t.Fatal("deep document accepted")
	}
	d = baseDefinition(t)
	d["steps"].([]any)[0].(map[string]any)["resource"].(map[string]any)["metadata"].(map[string]any)["name"] = "literal-${name}"
	_, steps, err := Render(d, map[string]any{"name": "never-interpolate", "input": map[string]any{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if steps[0].Resource.Metadata.Name != "literal-${name}" {
		t.Fatal("unexpected interpolation")
	}
}
