package salad

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
)

var fetchedSchemes = []string{"file", "http", "https", "mailto"}

const noRefScope = -1

type expansion struct {
	scopedID  bool
	vocabTerm bool
	refScope  int
}

func (c *parseContext) expand(link string, rules expansion) (string, error) {
	if link == "@id" || link == "@type" {
		return link, nil
	}
	if _, found := c.lookup(link); rules.vocabTerm && found {
		return link, nil
	}
	if prefix, rest, found := strings.Cut(link, ":"); found {
		if namespace, known := c.lookup(prefix); known {
			link = namespace + rest
		}
	}
	expanded, err := resolve(link, c.baseURI, rules)
	if err != nil || !rules.vocabTerm {
		return expanded, err
	}
	return c.term(expanded)
}

func (c *parseContext) term(link string) (string, error) {
	if parsed, err := url.Parse(link); err != nil || parsed.Scheme == "" {
		return "", errors.New("Term '" + link + "' not in vocabulary")
	}
	for _, terms := range []map[string]string{c.namespaces, vocabulary} {
		last := ""
		for name, uri := range terms {
			if uri == link {
				last = max(last, name)
			}
		}
		if last != "" {
			return last, nil
		}
	}
	return link, nil
}

func (c *parseContext) lookup(name string) (string, bool) {
	if uri, found := c.namespaces[name]; found {
		return uri, true
	}
	uri, found := vocabulary[name]
	return uri, found
}

func resolve(link string, baseURI string, rules expansion) (string, error) {
	if strings.HasPrefix(link, "_:") {
		return link, nil
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	isExpression := strings.HasPrefix(link, "$(") || strings.HasPrefix(link, "${")
	if slices.Contains(fetchedSchemes, parsed.Scheme) || isExpression {
		return link, nil
	}
	base, err := url.Parse(baseURI)
	if err != nil {
		return "", err
	}
	var segments []string
	switch {
	case parsed.Fragment != "":
		return base.ResolveReference(parsed).String(), nil
	case rules.scopedID:
		if base.Fragment != "" {
			segments = []string{base.Fragment}
		}
		segments = append(segments, parsed.Path)
	case rules.refScope != noRefScope:
		segments = strings.Split(base.Fragment, "/")
		segments = segments[:max(len(segments)-rules.refScope, 0)]
		segments = append(segments, link)
	default:
		return base.ResolveReference(parsed).String(), nil
	}
	base.Fragment, base.RawFragment = strings.Join(segments, "/"), ""
	return base.String(), nil
}

func documentURI(file string) (string, error) {
	if parsed, err := url.Parse(file); err == nil && slices.Contains(fetchedSchemes, parsed.Scheme) {
		return file, nil
	}
	absolute, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute)}
	return uri.String(), nil
}

func blankNode() string {
	var bytes [16]byte
	rand.Read(bytes[:])
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	return fmt.Sprintf("_:%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:])
}
