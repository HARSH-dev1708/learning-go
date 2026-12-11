package main

import "fmt"

func main(){
	var username string = "Harsh"
	var score int // Defaults to 0 (Go's "zero value")

	var language = "Go" // Type inferred from the value
	fmt.Println("Username:", username)
	fmt.Println("Score:", score)
	fmt.Println("Language:", language)

	version := 1.22 // Inferred type is float64
	fmt.Printf("Type of version: %T\n", version)

	// Printing type of a variable
	fmt.Printf("Type of username: %T\n", username)
	fmt.Printf("Type of score: %T\n", score)
	fmt.Printf("Type of language: %T\n", language)


	const appName = "LearningGo"
	const maxRetries = 3
	fmt.Println("App Name:", appName)

	const (
		StatusPending = iota // 0
		StatusRunning        // 1
		StatusDone           // 2
	)
	fmt.Println("Status Pending:", StatusPending)
	fmt.Println("Status Running:", StatusRunning)
	fmt.Println("Status Done:", StatusDone)
}