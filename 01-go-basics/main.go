package main

import (
	"fmt"
	"os"
)
func main(){
	fmt.Println("hi!")

	fmt.Printf("the program is at %s, the first argument is %s\n", os.Args[0], os.Args[1]);
	// fmt.Println(os.Args[0]) // first args

}