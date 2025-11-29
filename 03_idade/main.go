package main

import "fmt"

func somaFn(num1, num2 int) int {
	return num1 + num2
}

func main() {
	var idade int 
	 
	fmt.Println("Digite sua idade? ")
	fmt.Scanln(&idade)

	if idade > 18 {
		fmt.Println("você é de maior meu chapa")
	} else {
		fmt.Println("você ainda é uma criancinha.")
	}
}