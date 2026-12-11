package salad

import (
	"errors"

	"go.yaml.in/yaml/v3"
)

func parseIDMap[T any](node *yaml.Node, ctx *parseContext, subject string, predicate string, inner loader[T]) (T, error) {
	var zero T
	node = resolveAlias(node)
	if node.Kind != yaml.MappingNode {
		return inner(node, ctx)
	}
	sequence := *node
	sequence.Kind, sequence.Tag, sequence.Content = yaml.SequenceNode, "!!seq", nil
	for i := 0; i+1 < len(node.Content); i += 2 {
		entry, err := mapEntry(node.Content[i], resolveAlias(node.Content[i+1]), subject, predicate)
		if err != nil {
			return zero, newError(node.Content[i], ctx, err.Error())
		}
		sequence.Content = append(sequence.Content, entry)
	}
	return inner(&sequence, ctx)
}

func mapEntry(key *yaml.Node, value *yaml.Node, subject string, predicate string) (*yaml.Node, error) {
	entry := *value
	if value.Kind != yaml.MappingNode {
		if predicate == "" {
			return nil, errors.New("No mapPredicate")
		}
		entry.Kind, entry.Tag = yaml.MappingNode, "!!map"
		entry.Content = []*yaml.Node{stringNode(key, predicate), value}
	}
	entry.Content = append(withoutKey(entry.Content, subject), stringNode(key, subject), key)
	return &entry, nil
}

func withoutKey(content []*yaml.Node, name string) []*yaml.Node {
	var kept []*yaml.Node
	for i := 0; i+1 < len(content); i += 2 {
		if content[i].Value != name {
			kept = append(kept, content[i], content[i+1])
		}
	}
	return kept
}

func stringNode(position *yaml.Node, value string) *yaml.Node {
	return &yaml.Node{
		Kind:   yaml.ScalarNode,
		Tag:    "!!str",
		Value:  value,
		Line:   position.Line,
		Column: position.Column,
	}
}
