package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"go-ulid/common"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <count>")
		os.Exit(1)
	}

	count, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Printf("Invalid count: %v\n", err)
		os.Exit(1)
	}

	if count <= 0 {
		fmt.Println("Count must be greater than 0")
		os.Exit(1)
	}

	for i := 0; i < count; i++ {
		id := common.NewULID()

		// Extract timestamp from ULID (first 48 bits)
		ms := id.Time()
		timestamp := time.UnixMilli(int64(ms))

		// Format with timezone offset like: 2025-11-11 14:48:47.661+05:30
		formatted := timestamp.Format("2006-01-02 15:04:05.000-07:00")

		fmt.Printf("%s %s\n", id.String(), formatted)

		// Sleep for 1ms to ensure different timestamps
		time.Sleep(time.Millisecond)
	}
}
