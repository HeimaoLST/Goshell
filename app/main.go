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

func main() {
	// TODO: Uncomment the code below to pass the first stage
	for {

		fmt.Fprint(os.Stdout, "$ ")
		var command string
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
		}
		fmt.Fprintf(os.Stdout, "%s: command not found\n", command)

	}
}
