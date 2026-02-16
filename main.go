package main

import "fmt"

func main() {
	message := "Bonjour, le monde!"
	fmt.Println(FonctionQuiRetourneUneValeur(message))
}


func FonctionQuiRetourneUneValeur(message string) string {
	return fmt.Sprintf("Le message est : %s", message)
}