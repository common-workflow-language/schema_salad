package salad

import "go.yaml.in/yaml/v3"

func stringNode(position *yaml.Node, value string) *yaml.Node {
	return &yaml.Node{
		Kind:   yaml.ScalarNode,
		Tag:    "!!str",
		Value:  value,
		Line:   position.Line,
		Column: position.Column,
	}
}

func sequenceNode(position *yaml.Node, content ...*yaml.Node) *yaml.Node {
	return &yaml.Node{
		Kind:    yaml.SequenceNode,
		Tag:     "!!seq",
		Content: content,
		Line:    position.Line,
		Column:  position.Column,
	}
}

func mappingNode(position *yaml.Node, content ...*yaml.Node) *yaml.Node {
	return &yaml.Node{
		Kind:    yaml.MappingNode,
		Tag:     "!!map",
		Content: content,
		Line:    position.Line,
		Column:  position.Column,
	}
}

func fieldNode(node *yaml.Node, name string) *yaml.Node {
	node = resolveAlias(node)
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == name && !isNull(node.Content[i+1]) {
			return node.Content[i+1]
		}
	}
	return nil
}
