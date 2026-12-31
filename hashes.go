package main

import (
	"crypto/sha512"
	"fmt"
)

func get_hash(s string) []byte {
	hash := sha512.New()
	hash.Write([]byte(s))

	var hash_result []byte = hash.Sum(nil)
	return hash_result
}

func log_dupl_hashes(hashes [][]byte) {
	var bound_count int = len(hashes)

	for i := 0; i < len(hashes); i++ {
		if bound_count >= max_bounds {
			fmt.Println("[log duplicate hashes]: Max bounds!")
			return
		}

		for next := 1 + i; next < len(hashes); next++ {
			if string(hashes[i]) == string(hashes[next]) {
				fmt.Printf(
					"Duplicate hash found: %x\n", hashes[next])
			}
		}
	}
}
