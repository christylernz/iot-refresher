package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	url := flag.String("url", "", "Url to search and check for links")
	flag.Parse()
	fmt.Println("Requesting URL: " + *url)
	status, content := GetContentUsingHTTP(&http.Client{}, *url)
	fmt.Printf("Status: %d\n", status)
	fmt.Printf("Content Length: %d\n", len(content))

	htmlBody := GetHTMLBodyFromContent(content)
	if htmlBody != nil {
		fmt.Println("Successfully parsed HTML body")
	} else {
		fmt.Println("Failed to parse HTML body")
	}
}

// GetContentUsingHTTP retrieves the content of the specified URL using the provided HTTP client.
// It returns the HTTP status code and the content as a string.
func GetContentUsingHTTP(client *http.Client, url string) (int, string) {
	//Get Content Using HTTP with status
	resp, err := client.Get(url)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return status, err.Error()
	}
	return status, string(content)
}

func GetHTMLBodyFromContent(content string) *html.Node {
	reader := strings.NewReader(content)
	doc, err := html.Parse(reader)
	if err != nil {
		return nil
	}
	return doc
}
