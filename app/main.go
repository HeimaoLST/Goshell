package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

type UnitStruct struct{}

func main() {
	// TODO: Uncomment the code below to pass the first stage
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
				if len(arr) == 1 {
					fmt.Fprintf(os.Stdout, "%s: wrong argument\n", arr[0])
					continue
				}
				if _, ok := commandMap[arr[1]]; ok {
					fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", arr[1])
				} else {
					fmt.Fprintf(os.Stdout, "%s: not found\n", arr[1])
				}
				continue
			}
		}

		fmt.Fprintf(os.Stdout, "%s: command not found\n", arr[0])

	}
}
