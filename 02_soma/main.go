package main

import "fmt"

func somaFn(num1, num2 int) int {
	return num1 + num2
}

func main() {
	var num1, num2 int 
	 
	fmt.Println("Digite um número? ")
	fmt.Scanln(&num1)

	fmt.Println("Digite outro número? ")
	fmt.Scanln(&num2)

	resultado := somaFn(num1, num2)
	fmt.Printf("a soma dos dois é: %d", resultado)
}