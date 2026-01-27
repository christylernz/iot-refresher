package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/html"
)

const (
	expectTagName = "html"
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

// Get Html page from body
func TestGetHTMLBodyFromContent(test *testing.T) {
	content := "<html><body><a href=\"http://example.com\">Example</a></body></html>"
	var htmlBody *html.Node = GetHTMLBodyFromContent(content)
	if htmlBody == nil {
		test.Error("Expected non-nil HTML body")
	}
	if htmlBody.FirstChild.Data != expectTagName {
		test.Errorf("Expected HTML tag to have first child data '%s', got '%s'", expectTagName, htmlBody.FirstChild.Data)
	}
}

//Parse Page and get list of urls
