package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <wordlist_path> <site_domain>\n", os.Args[0])
		os.Exit(1)
	}

	wordlist := args[0]
	domain := args[1]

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

	domain = strings.TrimSpace(domain)
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "./")

	var foundSubs int

	fmt.Printf("Results:\n\n")

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		line = strings.ToLower(strings.Trim(line, "."))

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		target := fmt.Sprintf("%s.%s", line, domain)

		ips, err := net.LookupHost(target)

		if err == nil {
			foundSubs++
			fmt.Printf("[+] Subdomain found: %s -> IP: %v\n", target, ips)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading wordlist: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nDone! Found %d subdomains.\n", foundSubs)
}
