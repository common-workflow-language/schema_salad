package salad

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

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
	data, err := fetch(uri)
	if err != nil {
		return nil, nil, err
	}
	return stringNode(target, string(data)), ctx, nil
}

func importDocument(_ *yaml.Node, uri string, ctx *parseContext) (*yaml.Node, *parseContext, error) {
	data, err := fetch(uri)
	if err != nil {
		return nil, nil, err
	}
	return parseDocument(data, uri, uri, ctx.namespaces)
}

func parseDocument(data []byte, file string, uri string, namespaces map[string]string) (*yaml.Node, *parseContext, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, nil, err
	}
	if len(document.Content) == 0 {
		return nil, nil, errors.New(file + ": empty document")
	}
	location, err := url.Parse(uri)
	if err != nil {
		return nil, nil, err
	}
	base := *location
	base.Fragment, base.RawFragment = "", ""
	ctx := &parseContext{file: file, fileURI: location, baseURI: base.String(), namespaces: namespaces}
	root, ctx, err := documentContext(document.Content[0], ctx)
	if err != nil {
		return nil, nil, err
	}
	ctx.docRoot = ctx.baseURI
	return root, ctx, nil
}

func fetch(uri string) ([]byte, error) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme == "file" {
		return os.ReadFile(filepath.FromSlash(parsed.Path))
	}
	response, err := httpClient.Get(uri)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return nil, errors.New(response.Status)
	}
	return io.ReadAll(response.Body)
}
