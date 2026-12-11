package salad

import "go.yaml.in/yaml/v3"

func loadScalar[T any](node *yaml.Node, ctx *loadContext, expected string, tags ...string) (T, error) {
	var value T
	node = resolveAlias(node)
	for _, tag := range tags {
		if node.Kind == yaml.ScalarNode && node.ShortTag() == tag {
			if err := node.Decode(&value); err != nil {
				return value, newError(node, ctx, "invalid "+expected, err)
			}
			return value, nil
		}
	}
	return value, newError(node, ctx, "expected "+expected+", got "+describe(node))
}

func loadString(node *yaml.Node, ctx *loadContext) (string, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!timestamp" {
		return node.Value, nil
	}
	return loadScalar[string](node, ctx, "string", "!!str")
}

func loadInt(node *yaml.Node, ctx *loadContext) (int32, error) {
	return loadScalar[int32](node, ctx, "int", "!!int")
}

func loadLong(node *yaml.Node, ctx *loadContext) (int64, error) {
	return loadScalar[int64](node, ctx, "long", "!!int")
}

func loadFloat(node *yaml.Node, ctx *loadContext) (float64, error) {
	return loadScalar[float64](node, ctx, "float", "!!float", "!!int")
}

func loadBool(node *yaml.Node, ctx *loadContext) (bool, error) {
	return loadScalar[bool](node, ctx, "boolean", "!!bool")
}

func loadNull(node *yaml.Node, ctx *loadContext) (any, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null" {
		return nil, nil
	}
	return nil, newError(node, ctx, "expected null, got "+describe(node))
}
