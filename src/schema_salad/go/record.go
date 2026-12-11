package salad

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type recordReader struct {
	node     *yaml.Node
	ctx      *parseContext
	docRoot  string
	values   map[string]*yaml.Node
	keys     []*yaml.Node
	known    []string
	failures []error
}

func newRecordReader(node *yaml.Node, ctx *parseContext) (*recordReader, error) {
	node = resolveAlias(node)
	if node.Kind != yaml.MappingNode {
		return nil, wrongType(node, ctx, "an object")
	}
	reader := &recordReader{
		node:    node,
		ctx:     ctx.nested(),
		docRoot: ctx.docRoot,
		values:  map[string]*yaml.Node{},
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		reader.keys = append(reader.keys, key)
		reader.values[key.Value] = node.Content[i+1]
	}
	return reader, nil
}

func (r *recordReader) fail(node *yaml.Node, message string, causes ...error) {
	r.failures = append(r.failures, newError(node, r.ctx, message, causes...))
}

func (r *recordReader) invalid(node *yaml.Node, name string, cause error) {
	r.fail(node, "the `"+name+"` field is not valid because:", cause)
}

func requiredField[T any](r *recordReader, name string, load loader[T]) T {
	var value T
	if node, found := r.values[name]; !found || isNull(node) {
		r.known = append(r.known, name)
		message := "missing required field `" + name + "`"
		r.fail(r.node, message)
		return value
	}
	return optionalField(r, name, load)
}

func optionalField[T any](r *recordReader, name string, load loader[T]) T {
	var value T
	r.known = append(r.known, name)
	node, found := r.values[name]
	if !found {
		return value
	}
	node, ctx, err := resolveDirective(node, r.ctx)
	if err != nil {
		r.failures = append(r.failures, err)
		return value
	}
	value, err = load(node, ctx)
	if err != nil {
		r.invalid(node, name, err)
	}
	return value
}

func optionalID(r *recordReader, name string) string {
	r.known = append(r.known, name)
	node, found := r.values[name]
	if !found || isNull(node) {
		if r.docRoot != "" {
			return r.docRoot
		}
		return blankNode()
	}
	raw, err := parseString(node, r.ctx)
	if err == nil {
		raw, err = r.ctx.expand(raw, expansion{scopedID: true, refScope: noRefScope})
	}
	if err != nil {
		r.invalid(node, name, err)
		return ""
	}
	r.ctx.baseURI = raw
	return raw
}

func requiredID(r *recordReader, name string) string {
	if node, found := r.values[name]; (!found || isNull(node)) && r.docRoot == "" {
		r.known = append(r.known, name)
		r.fail(r.node, "missing "+name)
		return ""
	}
	return optionalID(r, name)
}

func classField[T ~string](r *recordReader, name string, class string, load loader[T]) T {
	value := requiredField(r, name, load)
	if value != "" && string(value) != class && string(value) != vocabulary[class] {
		r.fail(r.node, "tried `"+class+"` but")
	}
	return value
}

func (r *recordReader) finish(typeName string) (map[string]any, error) {
	extensions := map[string]any{}
	for _, key := range r.keys {
		if slices.Contains(r.known, key.Value) {
			continue
		}
		if !strings.Contains(key.Value, ":") {
			expected := "`" + strings.Join(r.known, "`, `") + "`"
			message := "invalid field `" + key.Value + "`, expected one of: " + expected
			r.fail(key, message)
			continue
		}
		var value any
		if err := r.values[key.Value].Decode(&value); err != nil {
			r.invalid(key, key.Value, err)
		}
		name, err := r.ctx.expand(key.Value, expansion{refScope: noRefScope})
		if err != nil {
			r.fail(key, err.Error())
		}
		extensions[name] = value
	}
	if r.failures != nil {
		failure := newError(r.node, r.ctx, "invalid "+typeName, r.failures...)
		failure.Record = typeName
		return nil, failure
	}
	return extensions, nil
}
