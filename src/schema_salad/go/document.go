package salad

import (
	"errors"
	"os"

	"go.yaml.in/yaml/v3"
)

func LoadDocument(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadDocumentBytes(data, path)
}

func LoadDocumentBytes(data []byte, file string) (any, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	if len(document.Content) == 0 {
		return nil, errors.New(file + ": empty document")
	}
	uri, err := documentURI(file)
	if err != nil {
		return nil, err
	}
	root, ctx, err := documentContext(document.Content[0], &parseContext{file: file, baseURI: uri})
	if err != nil {
		return nil, err
	}
	ctx.docRoot = ctx.baseURI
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
