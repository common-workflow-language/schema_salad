package salad

import (
	"errors"
	"strings"

	"go.yaml.in/yaml/v3"
)

func parseSecondaryFiles[T any](node *yaml.Node, ctx *parseContext, inner loader[T]) (T, error) {
	expanded, err := expandSecondaryFiles(resolveAlias(node))
	if err == nil {
		value, loadError := inner(expanded, ctx)
		if loadError == nil {
			return value, nil
		}
		err = loadError
	}
	value, fallbackError := inner(node, ctx)
	if fallbackError == nil {
		return value, nil
	}
	var zero T
	return zero, newError(resolveAlias(node), ctx, "invalid secondaryFiles", err, fallbackError)
}

func expandSecondaryFiles(node *yaml.Node) (*yaml.Node, error) {
	switch {
	case node.Kind == yaml.MappingNode:
		if err := checkPatternEntry(node); err != nil {
			return nil, err
		}
		return sequenceNode(node, node), nil
	case node.Kind == yaml.ScalarNode && node.ShortTag() == "!!str":
		return sequenceNode(node, patternEntry(node)), nil
	case node.Kind != yaml.SequenceNode:
		return nil, errors.New("Expected str or sequence of str")
	}
	sequence := *node
	sequence.Content = make([]*yaml.Node, len(node.Content))
	for i, child := range node.Content {
		child = resolveAlias(child)
		switch {
		case child.Kind == yaml.MappingNode:
			if err := checkPatternEntry(child); err != nil {
				return nil, err
			}
			sequence.Content[i] = child
		case child.Kind == yaml.ScalarNode && child.ShortTag() == "!!str":
			sequence.Content[i] = patternEntry(child)
		default:
			return nil, errors.New("Expected a string or sequence of (strings or mappings).")
		}
	}
	return &sequence, nil
}

func patternEntry(node *yaml.Node) *yaml.Node {
	pattern, optional := strings.CutSuffix(node.Value, "?")
	entry := *node
	entry.Kind, entry.Tag, entry.Value, entry.Style = yaml.MappingNode, "!!map", "", 0
	entry.Content = []*yaml.Node{stringNode(node, "pattern"), stringNode(node, pattern)}
	if optional {
		required := stringNode(node, "false")
		required.Tag = "!!bool"
		entry.Content = append(entry.Content, stringNode(node, "required"), required)
	}
	return &entry
}

func checkPatternEntry(node *yaml.Node) error {
	hasPattern := false
	for i := 0; i+1 < len(node.Content); i += 2 {
		switch key := node.Content[i].Value; key {
		case "pattern":
			hasPattern = true
		case "required":
		default:
			return errors.New("Unallowed values in secondaryFiles specification entry: " + key)
		}
	}
	if !hasPattern {
		return errors.New("Missing pattern in secondaryFiles specification entry")
	}
	return nil
}
