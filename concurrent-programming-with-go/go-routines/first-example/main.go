package main

import "fmt"

func printSomething(s string) {
	fmt.Println(s)
}
func main() {
	// go keyword tells the compiler that this function will be executed in a goroutine
	go printSomething("this is the first thing to be printed")

	printSomething("this is the second thing to be printed")
	printSomething("this is the third thing to be printed")
}
