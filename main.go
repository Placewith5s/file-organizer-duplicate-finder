package main

import (
	"fmt"
	"os"
)

func main() {
	var dir_to_read string
	fmt.Println("Type folder path: ")
	fmt.Scanln(&dir_to_read)

	if dir_to_read == "" {
		fmt.Println(
			"Invalid path or path not found! Please restart program! Exiting...")
		return
	}

	dir_entry, dir_err := os.ReadDir(dir_to_read)
	if dir_err != nil {
		fmt.Println(
			"Folder scan error! Folder entry:", dir_entry)
		fmt.Print(dir_err)
	}

	//fmt.Println("Folder entry:", dir_entry)
	do_extension(".ts", dir_entry, dir_to_read)
}
