package main

import (
	"errors"
	web "example/hello/web"
	"fmt"
	"os"
)

func main() {
	// fmt.Println("hi!")

	var length = len(os.Args)

	fmt.Println(length)

	if length == 1 {
		// fmt.Printf("the program is at %s", os.Args[0]);
		// fmt.Println("This programs expects a first parameter: $URL");
		// print("hello world");
		var err = errors.New("This programs expects a first parameter: $URL")
		fmt.Println(err.Error())
		os.Exit(1)
	}

	if length > 1 {
		fmt.Printf("the first argument is %s\n", os.Args[1])

		var res, err = web.Fetch(os.Args[1])

		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		} else {
			defer res.Body.Close()
			fmt.Printf("Result: %s %d\n", res.Status, res.StatusCode)
		}

	}

	// fmt.Println(os.Args[0]) // first args
}
