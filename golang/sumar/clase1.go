package main

import (
	"fmt"
	utils "module/utilidades"
)

func main() {
	var (
		numero1 int
		numero2 int
		numero3 int
		numero4 int
		suma int
	)

	utils.Encabezado("Jeison no sabe programar", 50)

	// Entrada de datos
	numero1 = utils.LeerInt("primer")
	numero2 = utils.LeerInt("segundo")
	numero3 = utils.LeerInt("tercer")
	numero4 = utils.LeerInt("cuarto")

	suma=calcSuma(numero1, numero2, numero3, numero4)
	utils.Linea(50)
	fmt.Println("La suma es", suma)

	utils.Linea(50)
	utils.Piramide(8, 50)
	utils.Linea(50)
}

func calcSuma(numeros... int) int { // ... recibo multiples parametros en forma de lista
	var suma int = 0
	for _, n := range numeros { // _ porque no me interesa el indice
		suma += n
	}
	return suma
}

