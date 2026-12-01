package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

func makeRequest(client *http.Client, url string) (int, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	request.Header.Set("Accept-Language", "en-US,en;q=0.9")

	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	_, _ = io.Copy(io.Discard, response.Body)

	return response.StatusCode, nil
}

func main() {
	args := os.Args[1:]

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <wordlist_path> <site_url>\n", os.Args[0])
		os.Exit(1)
	}

	protocols := []string{"https://", "http://"}

	wordlist := args[0]
	url := args[1]

	if !slices.ContainsFunc(protocols, func(protocol string) bool { return strings.HasPrefix(url, protocol) }) {
		url = "https://" + url
	}

	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(request *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}

	//checking validity of the url address
	if _, err := makeRequest(client, url); err != nil {
		fmt.Fprintf(os.Stderr, "Unavailable address: %s\n", url)
		os.Exit(1)
	}

	//checking validity of the wordlist
	file, err := os.Open(wordlist)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "File does not exist: %s\n", wordlist)
		} else {
			fmt.Fprintf(os.Stderr, "Failed to open file: %s\n", wordlist)
		}
		os.Exit(1)
	}
	defer file.Close()

	//main scan part
	var foundDirs []string
	var validCodes = []int{200, 301, 302, 403}

	fmt.Println("Results:\n")

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		directory := strings.TrimRight(url, "/") + "/" + strings.TrimLeft(line, "/")
		statusCode, err := makeRequest(client, directory)
		if err != nil {
			continue
		}
		if slices.Contains(validCodes, statusCode) {
			fmt.Printf("[%d] %s\n", statusCode, directory)
			foundDirs = append(foundDirs, directory)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading wordlist: %s", wordlist)
	}

	fmt.Printf("\nDone! Found %d directories.\n", len(foundDirs))
}
