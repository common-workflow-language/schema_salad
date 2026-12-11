package salad

import (
	"net/url"

	"go.yaml.in/yaml/v3"
)

type parseContext struct {
	file    string
	fileURI *url.URL
	baseURI string
	docRoot string

	namespaces map[string]string
	fetcher    Fetcher
	schemas    any
	keepLists  bool
}

func (c *parseContext) nested() *parseContext {
	child := *c
	child.docRoot = ""
	return &child
}

func (c *parseContext) metadata() documentMetadata {
	return documentMetadata{namespaces: c.namespaces, schemas: c.schemas}
}

func (c *parseContext) keepingLists() *parseContext {
	child := *c
	child.keepLists = true
	return &child
}

type loader[T any] func(*yaml.Node, *parseContext) (T, error)

func resolveAlias(node *yaml.Node) *yaml.Node {
	for node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	return node
}

func parseArray[T any](node *yaml.Node, ctx *parseContext, item loader[T]) ([]T, error) {
	node = resolveAlias(node)
	if node.Kind != yaml.SequenceNode {
		return nil, wrongType(node, ctx, "an array")
	}
	ctx = ctx.nested()
	values := make([]T, 0, len(node.Content))
	var failures []error
	ids := map[string]bool{}
	for _, child := range node.Content {
		child, childContext, err := resolveDirective(child, ctx)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if child.Kind == yaml.SequenceNode && !ctx.keepLists {
			if nested, err := parseArray(child, childContext, item); err == nil {
				values = append(values, nested...)
				continue
			}
		}
		value, err := item(child, childContext)
		if err != nil {
			failures = append(failures, newError(child, ctx, "array item is invalid because", err))
			continue
		}
		values = append(values, value)
		if id := fieldNode(child, "id"); id != nil {
			if ids[id.Value] {
				failures = append(failures, newError(id, ctx, "Duplicate field '"+id.Value+"'"))
			}
			ids[id.Value] = true
		}
	}
	if failures != nil {
		return nil, newError(node, ctx, "invalid array", failures...)
	}
	return values, nil
}

func parseMap[T any](node *yaml.Node, ctx *parseContext, item loader[T]) (map[string]T, error) {
	node = resolveAlias(node)
	if node.Kind != yaml.MappingNode {
		return nil, wrongType(node, ctx, "a map")
	}
	ctx = ctx.nested()
	values := map[string]T{}
	var failures []error
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		child, childContext, err := resolveDirective(node.Content[i+1], ctx)
		if err == nil {
			values[key.Value], err = item(child, childContext)
		}
		if err != nil {
			failures = append(failures, newError(key, ctx, "the `"+key.Value+"` field is not valid because:", err))
		}
	}
	if failures != nil {
		return nil, newError(node, ctx, "invalid map", failures...)
	}
	return values, nil
}

func subscoped[T any](name string, load loader[T]) loader[T] {
	return func(node *yaml.Node, ctx *parseContext) (T, error) {
		uri, err := ctx.expand(name, expansion{scopedID: true, refScope: noRefScope})
		if err != nil {
			var zero T
			return zero, newError(node, ctx, err.Error())
		}
		child := *ctx
		child.baseURI = uri
		return load(node, &child)
	}
}

func parseList[T any](node *yaml.Node, ctx *parseContext, inner loader[T]) (T, error) {
	return inner(node, ctx.keepingLists())
}

func isNull(node *yaml.Node) bool {
	return resolveAlias(node).ShortTag() == "!!null"
}

func parseNullable[T any](node *yaml.Node, ctx *parseContext, inner loader[T]) (T, error) {
	if isNull(node) {
		var zero T
		return zero, nil
	}
	return inner(node, ctx)
}

func parseOptional[T any](node *yaml.Node, ctx *parseContext, inner loader[T]) (*T, error) {
	if isNull(node) {
		return nil, nil
	}
	value, err := inner(node, ctx)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func erase[T any](load loader[T]) loader[any] {
	return func(node *yaml.Node, ctx *parseContext) (any, error) {
		value, err := load(node, ctx)
		if err != nil {
			return nil, err
		}
		return value, nil
	}
}

func anyOf(node *yaml.Node, ctx *parseContext, alternates ...loader[any]) (any, error) {
	var failures []error
	for _, alternate := range alternates {
		value, err := alternate(node, ctx)
		if err == nil {
			return value, nil
		}
		failures = append(failures, err)
	}
	if failure := classFailure(node, failures); failure != nil {
		return nil, failure
	}
	return nil, newError(node, ctx, "no alternative matched", failures...)
}

func classFailure(node *yaml.Node, failures []error) error {
	class := fieldNode(node, "class")
	if class == nil {
		return nil
	}
	for _, failure := range failures {
		if invalid, ok := failure.(*ValidationError); ok && invalid.Record == class.Value {
			return invalid
		}
	}
	return nil
}
