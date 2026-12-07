package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Blob struct {
	//size byte
	content string
	hash    [20]byte
}

func newBlob(data string) *Blob {
	sum := sha1.Sum([]byte(data))
	blob := &Blob{content: data, hash: sum}
	return blob
}

func find_index(input string, sub string) int {
	//fmt.Println("the string is:", input, " the sub=", sub)
	n := strings.Index(input, sub)
	if n == -1 {
		return -1
	}

	r := []rune(input[:n]) // start to end
	return len(r)
}

// Usage: your_program.sh <command> <arg1> <arg2> ...
func main() {
	objects := make(map[string]string)
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintf(os.Stderr, "Logs from your program will appear here!\n")
	blob_folder := ".git/objects"

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: mygit <command> [<args>...]\n")
		os.Exit(1)
	}

	switch command := os.Args[1]; command {
	case "hash-object":

		flag := os.Args[2]
		param := os.Args[3]
		//fmt.Println("cmd=", cmd, "flag=", flag, "param=", param)

		if flag == "-w" {

			b, err := os.ReadFile(param)
			if err != nil {
				panic(err)
			}
			content := string(b)
			content_len := len(content)

			// store data to blob object
			zlib_format := fmt.Sprintf("blob %d\x00%s", content_len, content)

			// computing blob and sha
			blob := newBlob(zlib_format)

			hx := hex.EncodeToString(blob.hash[:])
			hx = strings.TrimSpace(hx)
			objects[hx] = content

			sub_folder := hx[:2]
			file_name := hx[2:]
			//fmt.Println("zlib=", zlib_format)

			// convert to zlib
			var z_buffer bytes.Buffer
			w := zlib.NewWriter(&z_buffer)
			w.Write([]byte(zlib_format))
			w.Close()

			path := filepath.Join(blob_folder, sub_folder, file_name)
			dir := filepath.Dir(path)

			if err = os.MkdirAll(dir, 0755); err != nil {
				panic(err)
			}

			file, err := os.Create(path)

			if err != nil {
				panic(err)
			}
			defer file.Close()

			// write content to file
			if _, err := z_buffer.WriteTo(file); err != nil {
				panic(err)
			}

			fmt.Println(hx)
		}

	case "cat-file":
		flag := os.Args[2]
		hash := strings.TrimSpace(os.Args[3])
		//fmt.Println("hash=", hash)

		if flag == "-p" {
			// fetch from folder
			full_path := get_tree_hash_path(hash)

			if _, err := os.Stat(full_path); err != nil {
				panic(err)
			} else {
				if data, err := os.ReadFile(full_path); err != nil {
					panic(err)
				} else {

					//zlib decompress
					res := zlip_decompression(data)

					//p, err := io.ReadAll(r)
					if err != nil {
						panic(err)
					} else {
						//res_digit_str := fmt.Sprintf("%d", len(res))
						null_byte_len := len("\x00")
						sub_idx := find_index(res, "\x00")
						//fmt.Println("the sub index is ", sub_idx, "len of res is: ", null_byte_len)
						fmt.Print(res[sub_idx+null_byte_len:])
					}

				}

			}
		}
	case "ls-tree":
		flag := os.Args[2]
		tree_sha := os.Args[3]

		if flag == "--name-only" {
			//fmt.Println("ls- tree command --name-only", tree_sha)
			tree_folder := get_tree_hash_path(tree_sha)
			content, err := os.ReadFile(tree_folder)

			decomp := zlip_decompression(content)

			if err != nil {
				fmt.Println("error reading file: ", err)
				return
			}

			tree_data, _ := regexp.Compile("tree [a-z0-9]+\\0")
			obj_data, _ := regexp.Compile(" [a-zA-Z0-9_-]+\\0")
			//fmt.Printf("at %s formatted content is %s, contains tree=%s", tree_folder, decomp, tree_data.MatchString(decomp))

			// contains the tree header
			if tree_data.MatchString(decomp) {
				matched := tree_data.FindAllString(decomp, 1)
				decomp_new := strings.ReplaceAll(decomp, matched[0], "")
				res := obj_data.FindAllString(decomp_new, -1)
				//fmt.Println("data found=", obj_data.MatchString(decomp))
				for _, val := range res {
					new_val := strings.Trim(val, "\x00")
					fmt.Println(strings.TrimSpace(new_val))
				}

			}
		}

	case "init":
		//TODO: Uncomment the code below to pass the first stage!

		for _, dir := range []string{".git", ".git/objects", ".git/refs"} {
			if err := os.MkdirAll(dir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "Error creating directory: %s\n", err)
			}
		}

		headFileContents := []byte("ref: refs/heads/main\n")
		if err := os.WriteFile(".git/HEAD", headFileContents, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %s\n", err)
		}

		fmt.Println("Initialized git directory")

	default:
		fmt.Fprintf(os.Stderr, "Unknown command %s\n", command)
		os.Exit(1)
	}
}

func get_tree_hash_path(hash string) string {
	blob_folder := ".git/objects"
	sub_folder := hash[:2]
	file_name := hash[2:]
	file_slice := []string{blob_folder, sub_folder, file_name}
	full_path := strings.Join(file_slice, "/")
	return full_path
}

func zlip_decompression(data []byte) string {
	//reader for bytes
	b := bytes.NewReader(data)
	// create decompressor
	r, err := zlib.NewReader(b)
	if err != nil {
		panic(err)
	}

	defer r.Close() // close zlib readerr

	var sb strings.Builder

	if _, err := io.Copy(&sb, r); err != nil {
		panic(err)
	}

	res := sb.String()
	return res

}
