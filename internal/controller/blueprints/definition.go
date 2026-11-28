// Package blueprints stores reusable declarations and immutable deployment bookkeeping.
// It never resolves references, reads secrets, or executes resources.
package blueprints

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"

	"github.com/openctl/openctl/internal/templates"
	"github.com/openctl/openctl/pkg/protocol"
)

const MaxDocumentBytes = 1 << 20

var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func ValidName(name string) bool { return identifier.MatchString(name) }

type Parameter struct {
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Description string          `json:"description,omitempty"`
	Required    bool            `json:"required,omitempty"`
	Default     json.RawMessage `json:"default,omitempty"`
	Enum        []any           `json:"enum,omitempty"`
}
type Definition struct {
	Parameters []Parameter      `json:"parameters"`
	Steps      []StepDefinition `json:"steps"`
}
type StepDefinition struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	CreateOnly *bool          `json:"createOnly,omitempty"`
	Resource   map[string]any `json:"resource,omitempty"`
	Template   string         `json:"template,omitempty"`
	Params     map[string]any `json:"params,omitempty"`
}
type Step struct {
	ID             string             `json:"id"`
	Title          string             `json:"title"`
	CreateOnly     bool               `json:"createOnly"`
	Resource       *protocol.Resource `json:"resource"`
	IntentRevision string             `json:"intentRevision"`
}

func decode(data []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
func bounded(value any) error {
	b, err := json.Marshal(value)
	if err != nil || len(b) > MaxDocumentBytes {
		return fmt.Errorf("document must be valid JSON of at most %d bytes", MaxDocumentBytes)
	}
	count := 0
	var visit func(any, int) error
	visit = func(v any, depth int) error {
		count++
		if depth > 32 || count > 20000 {
			return fmt.Errorf("document nesting or value count exceeds limit")
		}
		switch x := v.(type) {
		case map[string]any:
			for _, child := range x {
				if err := visit(child, depth+1); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range x {
				if err := visit(child, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	var normalized any
	if err := json.Unmarshal(b, &normalized); err != nil {
		return err
	}
	return visit(normalized, 0)
}
func validValue(p Parameter, v any) bool {
	ok := false
	switch p.Type {
	case "string":
		_, ok = v.(string)
	case "bool":
		_, ok = v.(bool)
	case "object":
		_, ok = v.(map[string]any)
	case "int":
		n, number := v.(float64)
		ok = number && !math.IsInf(n, 0) && math.Trunc(n) == n && math.Abs(n) <= 9007199254740991
	}
	if !ok {
		return false
	}
	if len(p.Enum) == 0 {
		return true
	}
	for _, allowed := range p.Enum {
		if reflect.DeepEqual(v, allowed) {
			return true
		}
	}
	return false
}

// Parse validates structure and markers without needing parameter values or provider access.
func Parse(document map[string]any, registry *templates.Registry) (*Definition, error) {
	if err := bounded(document); err != nil {
		return nil, err
	}
	data, _ := json.Marshal(document)
	var def Definition
	if err := decode(data, &def); err != nil {
		return nil, fmt.Errorf("invalid definition: %w", err)
	}
	if len(def.Parameters) > 64 || len(def.Steps) == 0 || len(def.Steps) > 64 {
		return nil, fmt.Errorf("require 1-64 steps and at most 64 parameters")
	}
	params := map[string]Parameter{}
	for _, p := range def.Parameters {
		if !ValidName(p.Name) {
			return nil, fmt.Errorf("invalid parameter name")
		}
		if _, exists := params[p.Name]; exists {
			return nil, fmt.Errorf("duplicate parameter %q", p.Name)
		}
		switch p.Type {
		case "string", "int", "bool", "object":
		default:
			return nil, fmt.Errorf("parameter %q has invalid type", p.Name)
		}
		unconstrained := p
		unconstrained.Enum = nil
		for _, v := range p.Enum {
			if !validValue(unconstrained, v) {
				return nil, fmt.Errorf("parameter %q has invalid enum value", p.Name)
			}
		}
		if p.Default != nil {
			var v any
			if json.Unmarshal(p.Default, &v) != nil || !validValue(p, v) {
				return nil, fmt.Errorf("parameter %q has invalid default", p.Name)
			}
		}
		params[p.Name] = p
	}
	ids := map[string]bool{}
	targets := map[string]bool{}
	for _, s := range def.Steps {
		if !ValidName(s.ID) || ids[s.ID] {
			return nil, fmt.Errorf("invalid or duplicate step id")
		}
		ids[s.ID] = true
		if (s.Resource != nil) == (s.Template != "") {
			return nil, fmt.Errorf("step %q must choose exactly one resource or template", s.ID)
		}
		if s.Resource != nil && s.Params != nil {
			return nil, fmt.Errorf("raw step cannot contain template params")
		}
		if s.Template != "" && (registry == nil || registry.Get(s.Template) == nil) {
			return nil, fmt.Errorf("step %q has unknown template", s.ID)
		}
		if s.Template != "" {
			known := map[string]bool{}
			for _, p := range registry.Get(s.Template).Parameters {
				known[p.Name] = true
			}
			if _, marker := s.Params["$param"]; !marker {
				for name := range s.Params {
					if !known[name] {
						return nil, fmt.Errorf("step %q has unknown template parameter %q", s.ID, name)
					}
				}
			}
		}
		if _, marker := s.Resource["$param"]; s.Resource != nil && !marker {
			for key := range s.Resource {
				switch key {
				case "apiVersion", "kind", "metadata", "spec":
				default:
					return nil, fmt.Errorf("step %q has unsupported resource field %q", s.ID, key)
				}
			}
			for _, key := range []string{"apiVersion", "kind", "metadata"} {
				if s.Resource[key] == nil {
					return nil, fmt.Errorf("step %q requires resource %s", s.ID, key)
				}
			}
			if metadata, ok := s.Resource["metadata"].(map[string]any); ok {
				for key := range metadata {
					switch key {
					case "name", "labels", "annotations", "$param":
					default:
						return nil, fmt.Errorf("step %q has metadata unsupported by native Apply", s.ID)
					}
				}
			}
		}
		if _, err := substitute(s.Resource, params, nil, true); err != nil {
			return nil, err
		}
		if _, err := substitute(s.Params, params, nil, true); err != nil {
			return nil, err
		}
		// Detect static duplicate targets even when other fields are parameterized.
		if s.Resource != nil {
			av, a := s.Resource["apiVersion"].(string)
			kind, k := s.Resource["kind"].(string)
			metadata, _ := s.Resource["metadata"].(map[string]any)
			name, n := metadata["name"].(string)
			if a && k && n {
				key := av + "\x00" + kind + "\x00" + name
				if targets[key] {
					return nil, fmt.Errorf("duplicate resource target")
				}
				targets[key] = true
			}
		}
	}
	return &def, nil
}
func substitute(v any, defs map[string]Parameter, values map[string]any, validateOnly bool) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		if marker, exists := x["$param"]; exists {
			name, ok := marker.(string)
			if !ok || len(x) != 1 {
				return nil, fmt.Errorf("parameter marker must be exactly {\"$param\":\"name\"}")
			}
			if _, exists := defs[name]; !exists {
				return nil, fmt.Errorf("unknown parameter marker %q", name)
			}
			if validateOnly {
				return v, nil
			}
			value, exists := values[name]
			if !exists {
				return nil, fmt.Errorf("parameter %q is needed by a step", name)
			}
			return value, nil
		}
		out := make(map[string]any, len(x))
		for key, child := range x {
			value, err := substitute(child, defs, values, validateOnly)
			if err != nil {
				return nil, err
			}
			out[key] = value
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, child := range x {
			value, err := substitute(child, defs, values, validateOnly)
			if err != nil {
				return nil, err
			}
			out[i] = value
		}
		return out, nil
	default:
		return v, nil
	}
}
func Render(document, supplied map[string]any, registry *templates.Registry) (map[string]any, []Step, error) {
	def, err := Parse(document, registry)
	if err != nil {
		return nil, nil, err
	}
	if supplied == nil {
		supplied = map[string]any{}
	}
	if err := bounded(supplied); err != nil {
		return nil, nil, err
	}
	// JSON round-trip detaches caller maps and normalizes numeric types.
	data, _ := json.Marshal(supplied)
	values := map[string]any{}
	_ = json.Unmarshal(data, &values)
	defs := map[string]Parameter{}
	for _, p := range def.Parameters {
		defs[p.Name] = p
		v, exists := values[p.Name]
		if !exists && p.Default != nil {
			_ = json.Unmarshal(p.Default, &v)
			values[p.Name] = v
			exists = true
		}
		if !exists && p.Required {
			return nil, nil, fmt.Errorf("parameter %q is required", p.Name)
		}
		if exists && !validValue(p, v) {
			return nil, nil, fmt.Errorf("parameter %q has wrong type or is not an enum choice", p.Name)
		}
	}
	for name := range values {
		if _, exists := defs[name]; !exists {
			return nil, nil, fmt.Errorf("unknown parameter %q", name)
		}
	}
	steps := make([]Step, 0, len(def.Steps))
	targets := map[string]bool{}
	for _, s := range def.Steps {
		var resource *protocol.Resource
		if s.Resource != nil {
			raw, err := substitute(s.Resource, defs, values, false)
			if err != nil {
				return nil, nil, err
			}
			data, _ := json.Marshal(raw)
			resource = &protocol.Resource{}
			if err := decode(data, resource); err != nil {
				return nil, nil, fmt.Errorf("step %q has invalid resource: %w", s.ID, err)
			}
		} else {
			raw, err := substitute(s.Params, defs, values, false)
			if err != nil {
				return nil, nil, err
			}
			params, _ := raw.(map[string]any)
			known := map[string]bool{}
			for _, p := range registry.Get(s.Template).Parameters {
				known[p.Name] = true
			}
			for name := range params {
				if !known[name] {
					return nil, nil, fmt.Errorf("step %q has unknown template parameter %q", s.ID, name)
				}
			}
			resource, err = registry.Render(s.Template, params)
			if err != nil {
				return nil, nil, fmt.Errorf("step %q: %w", s.ID, err)
			}
		}
		if resource == nil || resource.APIVersion == "" || resource.Kind == "" || resource.Metadata.Name == "" {
			return nil, nil, fmt.Errorf("step %q requires complete resource target", s.ID)
		}
		if resource.Status != nil || resource.Metadata.Namespace != "" || resource.Metadata.UID != "" || resource.Metadata.CreatedAt != "" {
			return nil, nil, fmt.Errorf("step %q contains observation or metadata unsupported by native Apply", s.ID)
		}
		key := resource.APIVersion + "\x00" + resource.Kind + "\x00" + resource.Metadata.Name
		if targets[key] {
			return nil, nil, fmt.Errorf("duplicate resource target")
		}
		targets[key] = true
		createOnly := true
		if s.CreateOnly != nil {
			createOnly = *s.CreateOnly
		}
		steps = append(steps, Step{ID: s.ID, Title: s.Title, CreateOnly: createOnly, Resource: resource, IntentRevision: token()})
	}
	if err := bounded(steps); err != nil {
		return nil, nil, err
	}
	return values, steps, nil
}
