package main

import (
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

		fmt.Scanln(&command)
		//deal with the iput
		arr := strings.Split(command, " ")
		if arr[0] == "exit" {
			return
		}
		fmt.Fprintf(os.Stdout, "%s: command not found\n", command)

	}
}
