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

var reachableLinks sync.Map

var httpClient = &http.Client{Timeout: 30 * time.Second}

func fetch(uri string) ([]byte, error) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme == "file" {
		return os.ReadFile(filepath.FromSlash(parsed.Path))
	}
	response, err := httpClient.Get(uri)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return nil, errors.New(response.Status)
	}
	return io.ReadAll(response.Body)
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
