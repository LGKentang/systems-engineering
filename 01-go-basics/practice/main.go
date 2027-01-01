package main

import (
	// list "example/practice/helper"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

func validate_input(args_length int) {
	if args_length < 3 {
		fmt.Println("USAGE: go run . $URL $STATUS_CODE")
		os.Exit(1)
	}
}

func main() {
	args_length := len(os.Args)

	// list.PrintCmdLines(args_length)

	validate_input(args_length)

	url, status_code_str := os.Args[1], os.Args[2]

	status_code, err := strconv.Atoi(status_code_str)

	if err != nil {
		fmt.Printf("ERROR: expected status must be a number, got %s\n", status_code_str)
		fmt.Println(err.Error())
		os.Exit(1)
	}

	// handles edge cases
	response, err := http.Get(url)
	if err != nil { // if there's error
		fmt.Print("ERROR: ")
		fmt.Println(err.Error())
		os.Exit(1)
	}

	response_status_code := response.StatusCode

	response.Body.Close()

	if response_status_code == status_code {

		fmt.Printf("OK: %s returned %d\n", url, status_code)
		os.Exit(0)
	}
	if response_status_code != status_code {
		fmt.Printf("MISMATCH: %s expected %d, got %d\n", url, status_code, response_status_code)
		os.Exit(1)
	}
}
