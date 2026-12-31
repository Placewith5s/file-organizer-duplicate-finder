package main

import (
	"fmt"
	"os"
	"strings"
)

func log_extension(extension string, dir_entry []os.DirEntry) {
	var bound_count int = len(dir_entry)

	for i := 0; i < len(dir_entry); i++ {
		if bound_count >= max_bounds {
			fmt.Println("[log extension]: Max bounds!")
			return
		}

		if strings.HasSuffix(
			dir_entry[i].Name(), extension) {
			fmt.Println(dir_entry[i])
		}
	}
}

func move_extensions(old_path string, new_path string, nodot_ext string) {
	move_err := os.Rename(
		old_path,
		new_path)
	if move_err != nil {
		fmt.Printf("Cannot move %s folder!", nodot_ext)
		fmt.Print(move_err)
		return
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

	var bound_count int = len(dir_entry)
	var hashes [][]byte

	for i := 0; i < len(dir_entry); i++ {
		if bound_count >= max_bounds {
			fmt.Println("[organize extension]: Max bounds!")
			return
		}

		var target_file string = dir_entry[i].Name()
		var old_path string = dir_to_read + "/" + target_file
		var new_path string = nodot_ext + "/" + target_file

		file_content, read_err := os.ReadFile(
			old_path)
		if read_err != nil {
			fmt.Printf("Cannot get %s' file content!", target_file)
			fmt.Print(read_err)
			return
		}

		var new_hash []byte = get_hash(string(file_content))
		hashes = append(hashes, new_hash)

		if strings.HasSuffix(
			target_file, extension) {
			fmt.Printf(
				"Old path: %s New path: %s\n",
				old_path,
				new_path)

			var confirm_str string
			fmt.Println("Confirm? (y/n) ")
			fmt.Scanln(&confirm_str)

			if confirm_str == "n" {
				fmt.Println(
					"OK! Please restart program! Exiting...")
				return
			}

			move_extensions(
				old_path,
				new_path,
				nodot_ext)
		}
	}

	log_dupl_hashes(hashes)
}

func do_extension(extension string, dir_entry []os.DirEntry, dir_to_read string) {
	if len(dir_entry) == 0 {
		fmt.Println(
			"Empty folder. Please restart program! Exiting...")
		return
	}

	log_extension(extension, dir_entry)
	organize_extension(
		extension,
		dir_entry,
		dir_to_read)
}
