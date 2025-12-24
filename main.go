package main

import (
	"fmt"
	"time"

	"github.com/poodbooq/kv_assignment/kv"
)

func main() {
	store := kv.NewStore()

	// Basic set/get
	store.Set("greeting", "hello", 0)
	if val, ok := store.Get("greeting"); ok {
		fmt.Printf("greeting = %s\n", val)
	}

	// Set with TTL
	store.Set("temp", "expires soon", 2*time.Second)
	if val, ok := store.Get("temp"); ok {
		fmt.Printf("temp = %s\n", val)
	}

	// Wait for expiration
	fmt.Println("waiting 3 seconds...")
	time.Sleep(3 * time.Second)

	if _, ok := store.Get("temp"); !ok {
		fmt.Println("temp has expired")
	}

	// Delete
	store.Delete("greeting")
	if _, ok := store.Get("greeting"); !ok {
		fmt.Println("greeting was deleted")
	}

	fmt.Println("done!")
}
