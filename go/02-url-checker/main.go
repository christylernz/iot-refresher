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
