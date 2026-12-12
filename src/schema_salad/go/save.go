package salad

import (
	"fmt"
	"maps"
	"net/url"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

type documentMetadata struct {
	namespaces map[string]string
	schemas    any
}

type saveable interface {
	save(baseURI string, relativeURIs bool, top bool) map[string]any
}

// Save converts a loaded document back into maps, lists and scalar values.
func Save(value any, baseURI string, relativeURIs bool) any {
	return saveValue(value, baseURI, relativeURIs, true)
}

func saveValue(value any, baseURI string, relativeURIs bool, top bool) any {
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Invalid:
		return nil
	case reflect.String:
		return reflected.String()
	case reflect.Pointer:
		if reflected.IsNil() {
			return nil
		}
		if record, ok := value.(saveable); ok {
			return record.save(baseURI, relativeURIs, top)
		}
		return saveValue(reflected.Elem().Interface(), baseURI, relativeURIs, false)
	case reflect.Slice:
		if reflected.IsNil() {
			return nil
		}
		items := make([]any, reflected.Len())
		for i := range items {
			items[i] = saveValue(reflected.Index(i).Interface(), baseURI, relativeURIs, false)
		}
		return items
	case reflect.Map:
		if reflected.IsNil() {
			return nil
		}
		entries := map[string]any{}
		for _, key := range reflected.MapKeys() {
			entry := reflected.MapIndex(key).Interface()
			entries[fmt.Sprint(key.Interface())] = saveValue(entry, baseURI, relativeURIs, false)
		}
		return entries
	}
	return value
}

type recordSaver struct {
	metadata  documentMetadata
	parentURI string
	baseURI   string
	relative  bool
	result    map[string]any
}

func newRecordSaver(metadata documentMetadata, extensions map[string]any, parentURI string, id string, relative bool) *recordSaver {
	saver := &recordSaver{
		metadata:  metadata,
		parentURI: parentURI,
		baseURI:   id,
		relative:  relative,
		result:    map[string]any{},
	}
	if id == "" {
		saver.baseURI = parentURI
	}
	for name, value := range extensions {
		if relative {
			name = prefixURL(name, metadata.namespaces)
		}
		saver.result[name] = value
	}
	return saver
}

func (s *recordSaver) field(key string, value any) {
	if saved := saveValue(value, s.baseURI, s.relative, false); saved != nil {
		s.result[key] = saved
	}
}

func (s *recordSaver) id(key string, value string) {
	if value != "" {
		s.result[key] = s.shorten(value, s.parentURI, 0)
	}
}

func (s *recordSaver) uri(key string, value any, refScope int) {
	if saved := saveValue(value, s.baseURI, s.relative, false); saved != nil {
		s.result[key] = s.shorten(saved, s.baseURI, refScope)
	}
}

func (s *recordSaver) class(key string, value any) {
	name, ok := saveValue(value, s.baseURI, s.relative, false).(string)
	if !ok || name == "" {
		return
	}
	uri, found := s.metadata.namespaces[name]
	if !found {
		uri = vocabulary[name]
	}
	namespace := strings.TrimSuffix(uri, name)
	for _, terms := range []map[string]string{s.metadata.namespaces, vocabulary} {
		for _, prefix := range slices.Sorted(maps.Keys(terms)) {
			if uri != "" && terms[prefix] == namespace {
				s.result[key] = prefix + ":" + name
				return
			}
		}
	}
	s.result[key] = name
}

func (s *recordSaver) shorten(value any, baseURI string, refScope int) any {
	switch typed := value.(type) {
	case []any:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = s.shorten(item, baseURI, refScope)
		}
		return items
	case string:
		if s.relative {
			return relativeURI(typed, baseURI, refScope)
		}
	}
	return value
}

func (s *recordSaver) finish(top bool) map[string]any {
	if top && len(s.metadata.namespaces) > 0 {
		s.result["$namespaces"] = s.metadata.namespaces
	}
	if top && s.metadata.schemas != nil {
		s.result["$schemas"] = s.metadata.schemas
	}
	return s.result
}

func prefixURL(uri string, namespaces map[string]string) string {
	for _, prefix := range slices.Sorted(maps.Keys(namespaces)) {
		if rest, found := strings.CutPrefix(uri, namespaces[prefix]); found {
			return prefix + ":" + rest
		}
	}
	return uri
}

func relativeURI(uri string, baseURI string, refScope int) string {
	target, targetError := url.Parse(uri)
	base, baseError := url.Parse(baseURI)
	if uri == baseURI || targetError != nil || baseError != nil || target.Opaque != "" {
		return uri
	}
	if target.Scheme != base.Scheme || target.Host != base.Host {
		return uri
	}
	_, fragment, _ := strings.Cut(uri, "#")
	_, baseFragment, _ := strings.Cut(baseURI, "#")
	if target.EscapedPath() != base.EscapedPath() {
		relative, err := filepath.Rel(path.Dir(base.EscapedPath()), target.EscapedPath())
		if err != nil {
			return uri
		}
		if fragment != "" {
			relative += "#" + fragment
		}
		return filepath.ToSlash(relative)
	}
	prefix := baseFragment + "/"
	if refScope > 0 {
		segments := strings.Split(baseFragment, "/")
		prefix = strings.Join(segments[:max(len(segments)-refScope, 0)], "/")
		if prefix != "" {
			prefix += "/"
		}
	}
	return strings.TrimPrefix(fragment, prefix)
}
