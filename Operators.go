package main

import "fmt"

func main() {
	var i int = 10

	switch i {
	case 3:
		fmt.Println("not 10")
	case 10:
		fmt.Println("it is 10")
		fallthrough
	case 20:
		fmt.Println("it is 20")
		fallthrough
	default:
		fmt.Println("Hi fallthrough is executed")
	}
}
