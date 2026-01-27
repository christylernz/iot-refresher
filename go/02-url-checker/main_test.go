package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Get Content Using HTTP with status
func TestGetContentandStatusUsingHTTP(test *testing.T) {
	url := "http://example.com"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte("<html>Test Content</html>"))
	}))
	defer server.Close()
	status, content := GetContentUsingHTTP(server.Client(), url)
	if status != 200 {
		test.Errorf("Expected status 200, got %d", status)
	}
	if len(content) == 0 {
		test.Error("Expected non-empty content")
	}
}

//Get Html page from body

//Parse Page and get list of urls
