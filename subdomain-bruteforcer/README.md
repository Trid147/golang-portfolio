# Go Subdomain Bruteforcer

A lightweight, zero-dependency command-line DNS subdomain enumeration tool written in Go, inspired by `gobuster` and `subfinder`.

## Features

- **Zero External Dependencies:** Built exclusively with Go's standard library (`net`, `bufio`, `os`).
- **Smart Wordlist Parsing:** Automatically trims whitespace and skips empty lines or `#` comments.
- **IP Address Resolution:** Resolves and displays all associated IPv4/IPv6 addresses for every discovered subdomain.
- **Live Output:** Streams valid subdomains in real time as they resolve, followed by a final summary count.
- **Clean Error Handling:** Validates file paths and outputs errors to `stderr`.

## Prerequisites

- **Go 1.20+**

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/Trid147/golang-portfolio.git
   cd golang-portfolio/subdomain-bruteforcer
   ```

2. Build the binary:
   ```bash
   go build -o gosubbrute main.go
   ```

## Usage

```bash
./gosubbrute <wordlist_path> <site_domain>
```

### Example

```bash
./gosubbrute wordlist.txt example.com
```

### Sample Output

```text
Results:

[+] Subdomain found: www.example.com -> IP: [104.20.23.154 172.66.147.243]
[+] Subdomain found: mail.example.com -> IP:
[+] Subdomain found: api.example.com -> IP:

Done! Found 3 subdomains.
```

## Roadmap

- [ ] Add concurrent worker pool (`-t` flag for goroutine threads)
- [ ] Add DNS wildcard detection and filtering to prevent false positives
- [ ] Add configurable DNS lookup timeouts and custom resolvers (e.g., `1.1.1.1`, `8.8.8.8`)
- [ ] Export discovered subdomains and IPs to a file (`-o` flag)

## Disclaimer

This tool is intended strictly for educational purposes, authorized security testing, and scanning domains you own or have explicit permission to test.
