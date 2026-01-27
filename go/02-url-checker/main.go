package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
)

func main() {
	url := flag.String("url", "", "Url to search and check for links")
	flag.Parse()
	fmt.Println("Requesting URL: " + *url)
	status, content := GetContentUsingHTTP(&http.Client{}, *url)
	fmt.Printf("Status: %d\n", status)
	fmt.Printf("Content Length: %d\n", len(content))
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
