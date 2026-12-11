package salad

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"
)

var reachableLinks sync.Map

var httpClient = &http.Client{Timeout: 30 * time.Second}

type linkRules struct {
	expansion
	noLinkCheck bool
}

func parseURI[T any](node *yaml.Node, ctx *parseContext, rules linkRules, inner loader[T]) (T, error) {
	var zero T
	node = resolveAlias(node)
	if node.Kind != yaml.SequenceNode {
		expanded, err := expandLink(node, ctx, rules)
		if err != nil {
			return zero, err
		}
		return inner(expanded, ctx)
	}
	sequence := *node
	sequence.Content = make([]*yaml.Node, len(node.Content))
	for i, child := range node.Content {
		expanded, err := expandLink(resolveAlias(child), ctx, rules)
		if err != nil {
			return zero, err
		}
		sequence.Content[i] = expanded
	}
	return inner(&sequence, ctx)
}

func expandLink(node *yaml.Node, ctx *parseContext, rules linkRules) (*yaml.Node, error) {
	if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!str" {
		return node, nil
	}
	link, err := ctx.expand(node.Value, rules.expansion)
	if err != nil {
		return nil, newError(node, ctx, err.Error())
	}
	if !rules.noLinkCheck && !linkExists(link) {
		return nil, newError(node, ctx, "contains undefined reference to `"+link+"`")
	}
	expanded := *node
	expanded.Value = link
	return &expanded, nil
}

func linkExists(link string) bool {
	parsed, err := url.Parse(link)
	if err != nil {
		return true
	}
	switch parsed.Scheme {
	case "file":
		_, err := os.Stat(filepath.FromSlash(parsed.Path))
		return err == nil
	case "http", "https":
		return reachable(link)
	}
	return true
}

func reachable(link string) bool {
	if _, found := reachableLinks.Load(link); found {
		return true
	}
	response, err := httpClient.Head(link)
	if err != nil {
		return false
	}
	response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return false
	}
	reachableLinks.Store(link, true)
	return true
}
