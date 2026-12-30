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
	for i := 0; i < len(hashes); i++ {
		for next := 1 + i; next < len(hashes); next++ {
			if string(hashes[i]) == string(hashes[next]) {
				fmt.Printf(
					"Duplicate hash found: %x\n", hashes[next])
			}
		}
	}
}
