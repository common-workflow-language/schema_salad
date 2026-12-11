package salad

import "go.yaml.in/yaml/v3"

type loadContext struct {
	file string
}

type loader[T any] func(*yaml.Node, *loadContext) (T, error)

func resolveAlias(node *yaml.Node) *yaml.Node {
	for node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	return node
}

func loadArray[T any](node *yaml.Node, ctx *loadContext, item loader[T]) ([]T, error) {
	node = resolveAlias(node)
	if node.Kind != yaml.SequenceNode {
		return nil, newError(node, ctx, "expected an array, got "+describe(node))
	}
	values := make([]T, 0, len(node.Content))
	var failures []error
	for _, child := range node.Content {
		value, err := item(child, ctx)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		values = append(values, value)
	}
	if failures != nil {
		return nil, newError(node, ctx, "array has invalid items", failures...)
	}
	return values, nil
}

func erase[T any](load loader[T]) loader[any] {
	return func(node *yaml.Node, ctx *loadContext) (any, error) {
		value, err := load(node, ctx)
		if err != nil {
			return nil, err
		}
		return value, nil
	}
}

func anyOf(node *yaml.Node, ctx *loadContext, alternates ...loader[any]) (any, error) {
	var failures []error
	for _, alternate := range alternates {
		value, err := alternate(node, ctx)
		if err == nil {
			return value, nil
		}
		failures = append(failures, err)
	}
	return nil, newError(node, ctx, "no alternative matched", failures...)
}
