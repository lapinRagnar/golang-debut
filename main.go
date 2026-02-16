package main

import "fmt"

func main() {
	fmt.Println("salut tout le monde !")
	DisplayMessage()
	DisplayMessageWithParameter("Hello, World!")
}

func DisplayMessage() {
	fmt.Println("This is a message from the DisplayMessage function.")
}

func DisplayMessageWithParameter(message string) {
	fmt.Printf("mon message avec parametre : %v", message)
}

