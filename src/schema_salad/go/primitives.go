package salad

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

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
	return value, newError(node, ctx, "Expected a "+expected+" but got "+describe(node))
}

func loadString(node *yaml.Node, ctx *loadContext) (string, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!timestamp" {
		return node.Value, nil
	}
	return loadScalar[string](node, ctx, "str", "!!str")
}

func loadInt(node *yaml.Node, ctx *loadContext) (int32, error) {
	return loadScalar[int32](node, ctx, "int", "!!int")
}

func loadLong(node *yaml.Node, ctx *loadContext) (int64, error) {
	return loadScalar[int64](node, ctx, "int", "!!int")
}

func loadFloat(node *yaml.Node, ctx *loadContext) (float64, error) {
	return loadScalar[float64](node, ctx, "float", "!!float", "!!int")
}

func loadBool(node *yaml.Node, ctx *loadContext) (bool, error) {
	return loadScalar[bool](node, ctx, "bool", "!!bool")
}

func loadEnum[T ~string](node *yaml.Node, ctx *loadContext, symbols ...T) (T, error) {
	value, err := loadString(node, ctx)
	if err == nil && slices.Contains(symbols, T(value)) {
		return T(value), nil
	}
	names := make([]string, len(symbols))
	for i, symbol := range symbols {
		names[i] = "'" + string(symbol) + "'"
	}
	expected := "Expected one of (" + strings.Join(names, ", ") + ")"
	return "", newError(resolveAlias(node), ctx, expected)
}

func loadNull(node *yaml.Node, ctx *loadContext) (any, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null" {
		return nil, nil
	}
	return nil, newError(node, ctx, "Expected a null but got "+describe(node))
}
