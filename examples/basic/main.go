package main

import (
	"fmt"
	"log"

	"github.com/42Wor/maazdb-go/v2/maazdb"
)

func main() {
	fmt.Println("--- MaazDB Go Client ---")

	// 1. Connect (TLS 1.3 and HMAC-SHA256 Handshake are automatic)
	fmt.Println("Connecting...")
	db, err := maazdb.Connect("127.0.0.1", 8888, "admin", "admin")
	if err != nil {
		log.Fatalf("❌ Connection failed: %v", err)
	}
	defer db.Close()
	fmt.Println("✓ Connected securely via TLS 1.3")

	// 2. Run Queries
	queries := []string{
		"CREATE DATABASE go_test;",
		"USE go_test;",
		"CREATE TABLE go_users (id SERIAL PRIMARY KEY, name TEXT);",
		"INSERT INTO go_users (name) VALUES ('Gopher');",
		"INSERT INTO go_users (name) VALUES ('Maaz');",
		"SELECT * FROM go_users;",
	}

	for _, sql := range queries {
		fmt.Printf("\nExecuting: %s\n", sql)
		result, err := db.Query(sql)
		if err != nil {
			log.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("Server: %s\n", result)
		}
	}

	// Cleanup
	db.Query("DROP DATABASE go_test;")
	fmt.Println("\nConnection closed.")
}
