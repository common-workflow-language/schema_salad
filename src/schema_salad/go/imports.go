package salad

import (
	"errors"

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
	root, child, err := parseDocument(data, uri, uri, ctx.namespaces, ctx.fetcher)
	if err != nil || child.fileURI.Fragment == "" {
		return root, child, err
	}
	if entry, base := findByID(root, child, child.baseURI, uri); entry != nil {
		child.baseURI = base
		return entry, child, nil
	}
	return nil, nil, errors.New("no entry with id " + uri)
}

func findByID(node *yaml.Node, ctx *parseContext, baseURI string, uri string) (*yaml.Node, string) {
	node = resolveAlias(node)
	childBase := baseURI
	if id := fieldNode(node, "id"); id != nil {
		scoped := *ctx
		scoped.baseURI = baseURI
		expanded, err := scoped.expand(id.Value, expansion{scopedID: true, refScope: noRefScope})
		if err == nil && expanded == uri {
			return node, baseURI
		}
		if err == nil {
			childBase = expanded
		}
	}
	for _, child := range node.Content {
		if found, base := findByID(child, ctx, childBase, uri); found != nil {
			return found, base
		}
	}
	return nil, ""
}
