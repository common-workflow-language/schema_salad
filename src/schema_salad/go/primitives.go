package salad

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

func parseScalar[T any](node *yaml.Node, ctx *parseContext, expected string, tags ...string) (T, error) {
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

func parseString(node *yaml.Node, ctx *parseContext) (string, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!timestamp" {
		return node.Value, nil
	}
	return parseScalar[string](node, ctx, "str", "!!str")
}

func parseInt(node *yaml.Node, ctx *parseContext) (int32, error) {
	return parseScalar[int32](node, ctx, "int", "!!int")
}

func parseLong(node *yaml.Node, ctx *parseContext) (int64, error) {
	return parseScalar[int64](node, ctx, "int", "!!int")
}

func parseFloat(node *yaml.Node, ctx *parseContext) (float64, error) {
	return parseScalar[float64](node, ctx, "float", "!!float", "!!int")
}

func parseBool(node *yaml.Node, ctx *parseContext) (bool, error) {
	return parseScalar[bool](node, ctx, "bool", "!!bool")
}

func parseEnum[T ~string](node *yaml.Node, ctx *parseContext, symbols ...T) (T, error) {
	value, err := parseString(node, ctx)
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

func parseAny(node *yaml.Node, ctx *parseContext) (any, error) {
	node = resolveAlias(node)
	var value any
	if err := node.Decode(&value); err != nil || value == nil {
		return nil, newError(node, ctx, "Expected non-null")
	}
	return value, nil
}

func parseNull(node *yaml.Node, ctx *parseContext) (any, error) {
	node = resolveAlias(node)
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null" {
		return nil, nil
	}
	return nil, newError(node, ctx, "Expected a null but got "+describe(node))
}
