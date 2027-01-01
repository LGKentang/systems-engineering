package list

import (
	"fmt"
	"os"
)

func PrintCmdLines(args_length int) {
	for x := 0; x < args_length; x++ {
		fmt.Printf("Args %d = %s\n", x, os.Args[x])
	}
}
