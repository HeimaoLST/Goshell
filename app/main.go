package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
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
	commandMap := map[string]UnitStruct{}
	command := []string{"exit", "echo", "type", "pwd", "cd"}
	//init the commandmap
	for _, v := range command {
		commandMap[v] = UnitStruct{}
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {

		fmt.Fprint(os.Stdout, "$ ")

		scanner.Scan()
		line := scanner.Text()

		//deal with the iput
		arr := strings.Split(line, " ")
		command := arr[0]

		// if arr[0] == "exit" {
		// 	return
		// } else
		switch command {
		case "exit":
			{
				return
			}
		case "echo":
			{
				for _, v := range arr[1:] {
					shellPrint("%s ", v)
				}
				fmt.Fprintln(os.Stdin)
				continue
			}
		case "type":
			{
				targetCommand := arr[1]
				if len(arr) == 1 {
					shellPrint("%s: wrong argument\n", arr[0])
					continue
				}
				// search in builtin
				if searchInBuiltin(targetCommand, commandMap) {
					shellPrint("%s is a shell builtin\n", targetCommand)
					continue
				}

				//search in path
				path, ok, err := searchInPath(paths, targetCommand)
				if err != nil {
					continue
				}
				if ok {
					shellPrint("%s is %s\n", targetCommand, path)
				} else {
					shellPrint("%s: not found\n", targetCommand)
				}
				continue
			}
		case "pwd":
			{
				path, err := os.Getwd()
				if err != nil {
					continue
				}
				shellPrint("%s\n", path)
				continue
			}
		case "cd":
			{

				path := arr[1]
				if path == "~" {
					str, err := os.UserHomeDir()
					if err != nil {
						shellPrint("cd: %s: can't open the home directory\n", path)
						continue
					}
					_ = os.Chdir(str)
					continue
				}
				info, err := os.Stat(path)
				if err != nil {
					var pathErr *fs.PathError
					if errors.As(err, &pathErr) {
						shellPrint("cd: %s: No such file or directory\n", path)

					} else {
						shellPrint("cd: %s: %s\n", path, err.Error())
					}

					continue
				}
				if info.IsDir() {
					_ = os.Chdir(path)
					continue
				}
				shellPrint("cd: %s: No such file or directory\n", path)
				continue
			}
		}

		_, ok, err := searchInPath(paths, command)
		if err != nil {
			continue
		}
		if ok {
			cmd := exec.Command(command, arr[1:]...)
			output, err := cmd.CombinedOutput()
			if err != nil {
				continue
			}
			shellPrint("%s", output)
			continue
		}

		shellPrint("%s: command not found\n", arr[0])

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
			//0111 is the executable file
			if perm&0100 != 0 {
				return targetpath, true, nil
			}
		}
	}
	return "", false, nil
}

func shellPrint(format string, a ...any) {
	fmt.Fprintf(os.Stdout, format, a...)
}
func searchInBuiltin(command string, commandMap map[string]UnitStruct) bool {
	_, ok := commandMap[command]
	return ok
}

func searchInPath(paths []string, target string) (string, bool, error) {

	for _, path := range paths {
		path, found, err := existInDir(path, target)
		if err != nil {
			continue
		}
		if found {
			// fmt.Fprintf(os.Stdout, "%s is %s\n", targetCommand, path)
			return path, found, err

		}
	}
	return "", false, nil
}
