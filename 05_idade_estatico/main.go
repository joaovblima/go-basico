package main 

import "fmt"

func main () {
	var idade int
	const anoAtual = 2025

	for {

	fmt.Printf("Qual a sua idade?\n")
	_, err := fmt.Scanln(&idade)

	if err != nil {
		fmt.Println("Idade inválida. Digite novamente.")
		continue
	}
	anoDeNascimento := anoAtual - idade

	fmt.Printf("Ano de nascimento é %d.", anoDeNascimento)
	break
	}
	

}