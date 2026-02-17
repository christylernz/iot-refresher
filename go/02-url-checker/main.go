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
	urls := ParseURLsFromHTML(htmlBody)
	for index, link := range urls {
		fmt.Printf("%v: %s\n", index, link)
	}
}

// GetContentUsingHTTP retrieves the content of the specified URL using the provided HTTP client.
// It returns the HTTP status code and the content as a string.
func GetContentUsingHTTP(client *http.Client, url string) (int, string) {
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

// GetHTMLBodyFromContent parses the provided HTML content string and returns the root HTML node.
func GetHTMLBodyFromContent(content string) *html.Node {
	reader := strings.NewReader(content)
	doc, err := html.Parse(reader)
	if err != nil {
		return nil
	}
	return doc
}

// ParseURLsFromHTML extracts all URLs from anchor tags in the provided HTML node.
// TODO: should we handle other links like <img>. Handle relative URLs?
func ParseURLsFromHTML(node *html.Node) []string {
	var urls []string = []string{}
	for childNode := range node.ChildNodes() {
		if childNode.Type == html.ElementNode && childNode.Data == "a" {
			href := GetAttributeValue(childNode, "href")
			urls = append(urls, href)
		}
		childURLs := ParseURLsFromHTML(childNode)
		urls = append(urls, childURLs...)
	}
	return urls
}

// GetAttributeValue retrieves the value of the specified attribute from the given HTML node.
func GetAttributeValue(node *html.Node, attributeName string) string {
	attributeValue := ""
	for _, attribute := range node.Attr {
		if attribute.Key == attributeName {
			attributeValue = attribute.Val
			break
		}
	}
	return attributeValue
}
