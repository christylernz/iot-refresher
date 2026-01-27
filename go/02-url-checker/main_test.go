package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Get Content Using HTTP with status
func TestGetContentandStatusUsingHTTP(test *testing.T) {
	expectContent := "<html>Test Content</html>"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte(expectContent))
	}))
	defer server.Close()
	status, content := GetContentUsingHTTP(server.Client(), server.URL)
	if status != 200 {
		test.Errorf("Expected status 200, got %d", status)
	}
	if len(expectContent) != len(content) {
		test.Error("Expected content length does not match. Expected:", len(expectContent), "Got:", len(content))
	}
	if content != expectContent {
		test.Errorf("Expected content %s, got %s", expectContent, content)
	}
}

//Get Html page from body

//Parse Page and get list of urls
