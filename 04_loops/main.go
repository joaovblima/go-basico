package main

import "fmt"



/*func Main() {
	for i := 1; i <= 5; i++ {
		fmt.Printf("essa é a iteração numero %d\n", i)
	}
} */


func main() {
	var age int 
	for {
		fmt.Printf("por favor digite sua idade (obrigratorio ser maior que 18)\n")
		_, err := fmt.Scanln(&age)
		if err != nil {
			fmt.Println("entrada inválida, por favor, repita")
			continue
		}

		if age < 18 {
			fmt.Println("entrada inválida, por favor, repita")
			continue
		}
		break
	}
	fmt.Println("muito bem seja bem-vindo")
}