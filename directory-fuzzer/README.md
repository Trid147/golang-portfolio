# Go Directory Fuzzer

A lightweight, zero-dependency command-line web directory and endpoint scanner written in Go, inspired by `gobuster`.

## Features

- **Zero External Dependencies:** Built exclusively with Go's standard library (`net/http`, `bufio`, `slices`).
- **Connection Reuse:** Drains response bodies (`io.Discard`) to leverage HTTP Keep-Alive for faster sequential scanning.
- **Accurate Redirect Handling:** Disables automatic redirect following so `301` and `302` responses are reported accurately instead of masked by `200` landing pages.
- **Smart URL & Wordlist Parsing:** Automatically prepends `https://` if no scheme is provided, normalizes slashes, and skips blank lines or `#` comments.
- **Live Output:** Streams discovered endpoints and their HTTP status codes in real time.

## Prerequisites

- **Go 1.21+** (uses the standard library `slices` package)

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/trid147/golang-portfolio.git
   cd golang-portfolio/directory-fuzzer
   ```

2. Build the binary:
   ```bash
   go build -o godirfuzz main.go
   ```

## Usage

```bash
./godirfuzz <wordlist_path> <site_url>
```

### Example

```bash
./godirfuzz wordlist.txt https://example.com
```

You can also omit the protocol (defaults to `https://`):

```bash
./godirfuzz wordlist.txt example.com
```

### Sample Output

```text
Results:

[200] https://saturn-secrets.ru/login
[200] https://saturn-secrets.ru/register
[200] https://saturn-secrets.ru/dashboard
[200] https://saturn-secrets.ru/docs
[200] https://saturn-secrets.ru/openapi.json

Done! Found 4 directories.
```

## Valid Status Codes

By default, the scanner flags responses matching the following HTTP status codes:

| Code | Meaning |
| :--- | :--- |
| `200` | OK |
| `301` | Moved Permanently |
| `302` | Found (Temporary Redirect) |
| `403` | Forbidden |

## Roadmap

- [ ] Add concurrent worker pool (`-t` flag for goroutine threads)
- [ ] Add custom status code filtering (`-s` flag)
- [ ] Add file extension fuzzing (`-x` flag, e.g., `.php`, `.html`, `.json`)
- [ ] Export scan results to a file (`-o` flag)

## Disclaimer

This tool is intended strictly for educational purposes, authorized security testing, and scanning systems you own or have explicit permission to test.
