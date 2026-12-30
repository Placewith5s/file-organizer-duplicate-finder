package main

import (
	"fmt"
	"os"
	"strings"
)

func log_extension(extension string, dir_entry []os.DirEntry) {
	for i := 0; i < len(dir_entry); i++ {
		if strings.HasSuffix(
			dir_entry[i].Name(), extension) {
			fmt.Println(dir_entry[i])
		}
	}
}

func organize_extension(extension string, dir_entry []os.DirEntry, dir_to_read string) {
	var nodot_ext string = dir_to_read + "/../" + strings.Trim(extension, ".")

	folder_err := os.MkdirAll(nodot_ext, os.ModePerm)
	if folder_err != nil {
		fmt.Printf("Cannot create %s folder!", nodot_ext)
		fmt.Print(folder_err)
		return
	}

	for i := 0; i < len(dir_entry); i++ {
		var target_file string = dir_entry[i].Name()
		var old_path string = dir_to_read + "/" + target_file
		var new_path string = nodot_ext + "/" + target_file

		if strings.HasSuffix(
			target_file, extension) {

			move_err := os.Rename(
				old_path,
				new_path)
			if move_err != nil {
				fmt.Printf("Cannot move %s folder!", nodot_ext)
				fmt.Print(move_err)
				return
			}
		}
	}
}

func do_extension(extension string, dir_entry []os.DirEntry, dir_to_read string) {
	log_extension(extension, dir_entry)
	organize_extension(
		extension,
		dir_entry,
		dir_to_read)
}
