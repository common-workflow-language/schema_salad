package salad

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Fetcher interface {
	FetchText(uri string) ([]byte, error)
	CheckExists(uri string) bool
}

type DefaultFetcher struct {
	Client    *http.Client
	reachable sync.Map
}

func NewDefaultFetcher() *DefaultFetcher {
	return &DefaultFetcher{Client: &http.Client{Timeout: 30 * time.Second}}
}

var defaultFetcher = NewDefaultFetcher()

func (f *DefaultFetcher) FetchText(uri string) ([]byte, error) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme == "file" {
		return os.ReadFile(filepath.FromSlash(parsed.Path))
	}
	response, err := f.Client.Get(uri)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return nil, errors.New(response.Status)
	}
	return io.ReadAll(response.Body)
}

func (f *DefaultFetcher) CheckExists(uri string) bool {
	parsed, err := url.Parse(uri)
	if err != nil {
		return true
	}
	switch parsed.Scheme {
	case "file":
		_, err := os.Stat(filepath.FromSlash(parsed.Path))
		return err == nil
	case "http", "https":
		return f.isReachable(uri)
	}
	return true
}

func (f *DefaultFetcher) isReachable(uri string) bool {
	if _, found := f.reachable.Load(uri); found {
		return true
	}
	response, err := f.Client.Head(uri)
	if err != nil {
		return false
	}
	response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return false
	}
	f.reachable.Store(uri, true)
	return true
}
