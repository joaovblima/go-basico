package main

import "fmt"

func main() {
	fmt.Println(
		"HELLO GO WORLD. Lets build",
	)
	var nome string
	fmt.Println("Qual é o seu nome? ")
	fmt.Scanln(&nome)

	fmt.Printf("Bem-vindo ao mundo do Go %s\n", nome)
}