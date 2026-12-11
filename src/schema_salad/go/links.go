package salad

import (
	"go.yaml.in/yaml/v3"
)

type linkRules struct {
	expansion
	noLinkCheck bool
}

func parseURI[T any](node *yaml.Node, ctx *parseContext, rules linkRules, inner loader[T]) (T, error) {
	expanded, err := expandLinks(resolveAlias(node), ctx, rules)
	if err != nil {
		var zero T
		return zero, err
	}
	return inner(expanded, ctx)
}

func expandLinks(node *yaml.Node, ctx *parseContext, rules linkRules) (*yaml.Node, error) {
	if node.Kind != yaml.SequenceNode {
		return expandLink(node, ctx, rules)
	}
	sequence := *node
	sequence.Content = make([]*yaml.Node, len(node.Content))
	for i, child := range node.Content {
		expanded, err := expandLink(resolveAlias(child), ctx, rules)
		if err != nil {
			return nil, err
		}
		sequence.Content[i] = expanded
	}
	return &sequence, nil
}

func expandLink(node *yaml.Node, ctx *parseContext, rules linkRules) (*yaml.Node, error) {
	if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!str" {
		return node, nil
	}
	link, err := ctx.expand(node.Value, rules.expansion)
	if err != nil {
		return nil, newError(node, ctx, err.Error())
	}
	if !rules.noLinkCheck && !ctx.fetcher.CheckExists(link) {
		return nil, newError(node, ctx, "contains undefined reference to `"+link+"`")
	}
	expanded := *node
	expanded.Value = link
	return &expanded, nil
}
