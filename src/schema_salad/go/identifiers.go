package salad

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
)

var fetchedSchemes = []string{"file", "http", "https", "mailto"}

func expandID(id string, baseURI string) (string, error) {
	parsed, err := url.Parse(id)
	if err != nil {
		return "", err
	}
	isExpression := strings.HasPrefix(id, "$(") || strings.HasPrefix(id, "${")
	if slices.Contains(fetchedSchemes, parsed.Scheme) || isExpression {
		return id, nil
	}
	base, err := url.Parse(baseURI)
	if err != nil {
		return "", err
	}
	if parsed.Fragment != "" {
		return base.ResolveReference(parsed).String(), nil
	}
	fragment := parsed.Path
	if base.Fragment != "" {
		fragment = base.Fragment + "/" + fragment
	}
	base.Fragment, base.RawFragment = fragment, ""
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
