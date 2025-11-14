package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Read IDs
	idsFile, err := os.Open("ids.txt")
	if err != nil {
		panic(err)
	}
	defer idsFile.Close()

	var ids []string
	scanner := bufio.NewScanner(idsFile)
	for scanner.Scan() {
		ids = append(ids, scanner.Text())
	}

	// Read ULIDs output
	ulidsFile, err := os.Open("ulids_output.txt")
	if err != nil {
		panic(err)
	}
	defer ulidsFile.Close()

	var ulids []string
	var timestamps []string
	scanner = bufio.NewScanner(ulidsFile)
	for scanner.Scan() {
		line := scanner.Text()
		// Split on first space only
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 2 {
			ulids = append(ulids, parts[0])
			timestamps = append(timestamps, parts[1])
		}
	}

	// Generate SQL query
	fmt.Println("UPDATE ucardtransaction_transaction")
	fmt.Println("SET ")
	fmt.Println("    updated_at = CASE id")
	for i, id := range ids {
		fmt.Printf("        WHEN %s THEN '%s'::timestamptz\n", id, timestamps[i])
	}
	fmt.Println("    END,")
	fmt.Println("    ulid = CASE id")
	for i, id := range ids {
		fmt.Printf("        WHEN %s THEN '%s'\n", id, ulids[i])
	}
	fmt.Println("    END")
	fmt.Printf("WHERE id IN (%s)\n", strings.Join(ids, ", "))
	fmt.Println("RETURNING id, ulid, updated_at;")
}
