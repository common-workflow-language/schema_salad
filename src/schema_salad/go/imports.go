package salad

import (
	"go.yaml.in/yaml/v3"
)

func resolveDirective(node *yaml.Node, ctx *parseContext) (*yaml.Node, *parseContext, error) {
	node = resolveAlias(node)
	if node.Kind != yaml.MappingNode {
		return node, ctx, nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		var resolve func(*yaml.Node, string, *parseContext) (*yaml.Node, *parseContext, error)
		switch node.Content[i].Value {
		case "$import":
			resolve = importDocument
		case "$include":
			resolve = includeText
		default:
			continue
		}
		target := node.Content[i+1]
		uri, err := ctx.fileURI.Parse(target.Value)
		if err != nil {
			return nil, nil, newError(target, ctx, "invalid "+node.Content[i].Value, err)
		}
		resolved, child, err := resolve(target, uri.String(), ctx)
		if err != nil {
			return nil, nil, newError(target, ctx, "cannot load "+uri.String(), err)
		}
		return resolved, child, nil
	}
	return node, ctx, nil
}

func includeText(target *yaml.Node, uri string, ctx *parseContext) (*yaml.Node, *parseContext, error) {
	data, err := ctx.fetcher.FetchText(uri)
	if err != nil {
		return nil, nil, err
	}
	return stringNode(target, string(data)), ctx, nil
}

func importDocument(_ *yaml.Node, uri string, ctx *parseContext) (*yaml.Node, *parseContext, error) {
	data, err := ctx.fetcher.FetchText(uri)
	if err != nil {
		return nil, nil, err
	}
	return parseDocument(data, uri, uri, ctx.namespaces, ctx.fetcher)
}
