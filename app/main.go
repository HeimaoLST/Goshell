package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

type UnitStruct struct{}

func main() {
	// TODO: Uncomment the code below to pass the first stage
	path := os.Getenv("PATH")
	paths := strings.Split(path, string(os.PathListSeparator))
	commandMap := map[string]UnitStruct{"exit": {}, "echo": {}, "type": {}}

	for {

		fmt.Fprint(os.Stdout, "$ ")

		scanner := bufio.NewScanner(os.Stdin)

		scanner.Scan()
		line := scanner.Text()
		//deal with the iput
		arr := strings.Split(line, " ")
		// if arr[0] == "exit" {
		// 	return
		// } else
		switch arr[0] {
		case "exit":
			{
				return
			}
		case "echo":
			{
				for _, v := range arr[1:] {
					fmt.Fprintf(os.Stdout, "%s ", v)
				}
				fmt.Fprintln(os.Stdin)
				continue
			}
		case "type":
			{
				targetCommand := arr[1]
				if len(arr) == 1 {
					fmt.Fprintf(os.Stdout, "%s: wrong argument\n", arr[0])
					continue
				}
				// search in builtin
				if _, ok := commandMap[targetCommand]; ok {
					fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", targetCommand)
					continue
				}

				//search in path
				ok := false
				for _, path := range paths {
					path, found, err := existInDir(path, targetCommand)
					if err != nil {
						continue
					}
					if found {
						fmt.Fprintf(os.Stdout, "%s is %s\n", targetCommand, path)
						ok = true
						break

					}
				}
				if !ok {
					fmt.Fprintf(os.Stdout, "%s: not found\n", targetCommand)
				}
				continue
			}

		}

		fmt.Fprintf(os.Stdout, "%s: command not found\n", arr[0])

	}
}

func existInDir(dir, target string) (string, bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false, err
	}
	for _, e := range entries {
		if !e.IsDir() && e.Name() == target {
			targetpath := filepath.Join(dir, e.Name())
			info, err := os.Stat(targetpath)
			if err != nil {
				return "", false, err
			}
			perm := info.Mode().Perm()
			if perm&0100 != 0 {
				return targetpath, true, nil
			}
		}
	}
	return "", false, nil
}
