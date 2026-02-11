package utils

import (
	"net/http"
	"testing"
)

func TestGetTransport(t *testing.T) {
	// Test without proxy
	Proxy = ""
	tr := GetTransport()
	if tr != nil {
		t.Errorf("Expected nil transport when no proxy is set, got %v", tr)
	}

	// Test with proxy
	Proxy = "http://localhost:8080"
	tr = GetTransport()
	if tr == nil {
		t.Fatal("Expected non-nil transport when proxy is set")
	}

	ht, ok := tr.(*http.Transport)
	if !ok {
		t.Fatal("Expected *http.Transport")
	}

	if ht.TLSClientConfig == nil {
		t.Fatal("Expected TLSClientConfig to be set")
	}

	if !ht.TLSClientConfig.InsecureSkipVerify {
		t.Error("Expected InsecureSkipVerify to be true")
	}
}
