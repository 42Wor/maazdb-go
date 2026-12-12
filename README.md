# MaazDB-Go 🐹

**The Official Go Driver for MaazDB**

[🌐 Official Website](https://maazdb.vercel.app/)

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![Go](https://img.shields.io/badge/go-1.20%2B-blue.svg)
![Security](https://img.shields.io/badge/security-TLS_1.3-green)

`maazdb-go` is a high-performance, thread-safe Go client library for interacting with the MaazDB engine. It implements the multiplexed MaazDB Protocol v2.1 over a secure TLS 1.3 socket, allowing Go applications to communicate with your database safely and concurrently.

## 📦 Installation

```bash
go get github.com/42Wor/maazdb-go/v2
```

## ✨ Features
- **Asynchronous Multiplexing:** Dispatch multiple queries concurrently from different goroutines over a single TCP connection. Eliminates head-of-line blocking.
- **Cryptographic Handshake:** Built on the Protocol v2.1 challenge-response flow utilizing HMAC-SHA256 signatures to prevent driver spoofing.
- **Latency Optimized:** Automatically disables Nagle's algorithm natively (`TCP_NODELAY`) to eliminate network round-trip packet buffering delays.
- **0-RTT Safe Flight Auto-Opt-In:** The client automatically tags read-only queries (`SELECT`, `SHOW`, `DESCRIBE`) with the `FLAG_EARLY_DATA` protocol header to execute securely during the initial flight.
- **Secure by Default:** Wrapped securely over a TLS 1.3 socket layer.

## 🛠 Quickstart

Ensure your **MaazDB Server** is running on `127.0.0.1:8888`.

```go
package main

import (
	"fmt"
	"log"
	"github.com/42Wor/maazdb-go/v2/maazdb"
)

func main() {
    // 1. Establish a Secure Connection (TLS 1.3 & HMAC Handshake are handled automatically)
	db, err := maazdb.Connect("127.0.0.1", 8888, "admin", "admin")
	if err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
	defer db.Close()

    // 2. Execute SQL Commands
	db.Query("CREATE DATABASE go_app;")
	db.Query("USE go_app;")
	db.Query("CREATE TABLE users (id SERIAL PRIMARY KEY, name TEXT);")

    // 3. Insert Data
	db.Query("INSERT INTO users (name) VALUES ('Gopher');")

    // 4. Fetch Results
	results, _ := db.Query("SELECT * FROM users;")
	fmt.Printf("Results:\n%s\n", results)
}
```

## 🧪 Running Examples

```bash
go run examples/basic/main.go
go run examples/concurrent/main.go
```

## 📄 License
Distributed under the MIT License.