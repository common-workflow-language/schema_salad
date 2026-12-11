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
	return rootLoader(document.Content[0], &loadContext{file: file, baseURI: uri, docRoot: uri})
}
