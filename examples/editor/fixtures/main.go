package main

import "fmt"

// Greeting formats a welcome line for a caller.
func Greeting(name string) string {
	if name == "" {
		name = "world"
	}
	return fmt.Sprintf("Hello, %s!", name)
}

func main() {
	fmt.Println(Greeting("go-gpui-kit"))
}
