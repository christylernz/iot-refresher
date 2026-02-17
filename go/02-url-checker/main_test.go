package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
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
	content := "<html><body><a href='http://example.com'>Example</a></body></html>"
	htmlBody := GetHTMLBodyFromContent(content)
	if htmlBody == nil {
		test.Error("Expected non-nil HTML body")
	}
	if htmlBody.FirstChild.Data != expectTagName {
		test.Errorf("Expected HTML tag to have first child data '%s', got '%s'", expectTagName, htmlBody.FirstChild.Data)
	}
}

// Parse Page and get list of urls
func TestParsingURLsFromHTML(test *testing.T) {
	htmlContent := "<html><body><a href='http://example.com'>Example</a><a href='http://test.com/testfolder/'>Test</a></body></html>"
	inputHTML, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		test.Fatalf("Failed to parse HTML: %v", err)
	}
	var urls []string = ParseURLsFromHTML(inputHTML)
	if urls == nil {
		test.Error("Expected non-nil URL list")
	}
	//TODO: do we want to remove trailing slash from relative URL? Some servers may care about the difference so I'm unsure.
	expectedURLs := []string{"http://example.com", "http://test.com/testfolder/"}
	if len(urls) != len(expectedURLs) {
		test.Errorf("Expected %d URLs, got %d", len(expectedURLs), len(urls))
	}
	for i, url := range urls {
		if url != expectedURLs[i] {
			test.Errorf("Expected URL %s, got %s", expectedURLs[i], url)
		}
	}
}

func TestRemovingFragmentsandEmptyURLs(test *testing.T) {
	htmlContent := "<html><body><a href=\"http://example.com/page#section1\">With Fragment</a><a href=\"\">Empty</a><a href=\"#onlyfragment\">Only Fragment</a><a href=\"http://example.com/clean\">Clean</a></body></html>"
	inputHTML, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		test.Fatalf("Failed to parse HTML: %v", err)
	}
	var urls []string = ParseURLsFromHTML(inputHTML)
	if urls == nil {
		test.Error("Expected non-nil URL list")
	}
	expectedURLs := []string{"http://example.com/page", "http://example.com/clean"}
	for i, url := range urls {
		if url != expectedURLs[i] {
			test.Errorf("Expected URL %s, got %s", expectedURLs[i], url)
		}
	}

}

//TODO: I think this should be handled when we get the results back so we dont have to pass the base URL around.
/* func TestParsingRelativeURLsFromHTML(test *testing.T) {
	htmlContent := "<html><body><a href=\"/relative/path\">Relative</a><a href=\"http://absolute.com\">Absolute</a></body></html>"
	inputHTML, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		test.Fatalf("Failed to parse HTML: %v", err)
	}
	var urls []string = ParseURLsFromHTML(inputHTML)
	if urls == nil {
		test.Error("Expected non-nil URL list")
	}

} */

//Test removing duplicate links
