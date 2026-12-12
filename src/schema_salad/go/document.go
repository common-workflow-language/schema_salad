// Package salad loads, validates and saves documents of a Schema Salad schema.
package salad

import (
	"errors"
	"net/url"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// LoadDocument reads and validates the document at path, which may be a URL.
func LoadDocument(path string) (any, error) {
	read := os.ReadFile
	if strings.Contains(path, "://") {
		read = defaultFetcher.FetchText
	}
	data, err := read(path)
	if err != nil {
		return nil, err
	}
	return LoadDocumentBytes(data, path)
}

// LoadDocumentBytes validates data, resolving its references against file.
func LoadDocumentBytes(data []byte, file string) (any, error) {
	return LoadDocumentWithFetcher(data, file, defaultFetcher)
}

// LoadDocumentWithFetcher is like LoadDocumentBytes, but uses fetcher for references.
func LoadDocumentWithFetcher(data []byte, file string, fetcher Fetcher) (any, error) {
	uri, err := documentURI(file)
	if err != nil {
		return nil, err
	}
	root, ctx, err := parseDocument(data, file, uri, nil, fetcher)
	if err != nil {
		return nil, err
	}
	return rootLoader(root, ctx)
}

func documentContext(root *yaml.Node, ctx *parseContext) (*yaml.Node, *parseContext, error) {
	if root.Kind != yaml.MappingNode {
		return root, ctx, nil
	}
	body := *root
	body.Content = nil
	var graph *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		var err error
		switch key.Value {
		case "$base":
			err = value.Decode(&ctx.baseURI)
		case "$namespaces":
			err = value.Decode(&ctx.namespaces)
		case "$schemas":
			err = value.Decode(&ctx.schemas)
		case "$graph":
			graph = value
		default:
			body.Content = append(body.Content, key, value)
		}
		if err != nil {
			return nil, nil, newError(value, ctx, "invalid "+key.Value, err)
		}
	}
	if graph != nil {
		return graph, ctx, nil
	}
	return &body, ctx, nil
}

func parseDocument(data []byte, file string, uri string, namespaces map[string]string, fetcher Fetcher) (*yaml.Node, *parseContext, error) {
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
	ctx := &parseContext{file: file, fileURI: location, baseURI: base.String(), namespaces: namespaces, fetcher: fetcher}
	root, ctx, err := documentContext(document.Content[0], ctx)
	if err != nil {
		return nil, nil, err
	}
	ctx.docRoot = ctx.baseURI
	return root, ctx, nil
}
