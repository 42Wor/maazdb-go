package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/42Wor/maazdb-go/v2/maazdb"
)

func main() {
	fmt.Println("--- MaazDB Go Concurrent Multiplexing Test ---")

	db, err := maazdb.Connect("127.0.0.1", 8888, "admin", "admin")
	if err != nil {
		log.Fatalf("❌ Connection failed: %v", err)
	}
	defer db.Close()

	db.Query("CREATE DATABASE go_bench;")
	db.Query("USE go_bench;")
	db.Query("CREATE TABLE bench_data (id SERIAL PRIMARY KEY, val INT);")

	fmt.Println("Firing 100 concurrent INSERT queries over a single connection...")
	
	start := time.Now()
	var wg sync.WaitGroup

	// Fire 100 queries simultaneously
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func(val int) {
			defer wg.Done()
			sql := fmt.Sprintf("INSERT INTO bench_data (val) VALUES (%d);", val)
			_, err := db.Query(sql)
			if err != nil {
				log.Printf("Query failed: %v", err)
			}
		}(i)
	}

	// Wait for all to finish
	wg.Wait()
	duration := time.Since(start)

	fmt.Printf("✓ 100 concurrent queries completed in %v\n", duration)

	// Verify
	res, _ := db.Query("SELECT COUNT(*) FROM bench_data;")
	fmt.Printf("Verification (Should be 100): %s\n", res)

	db.Query("DROP DATABASE go_bench;")
}
