package main

import (
	"fmt"
	utils "module/utilidades"
	"strings"
	rand "math/rand"
)

func main() {
	// Declaracion de variables
	var (
		secreto int = rand.Intn(20) + 1
		num int = 0
		alias string = ""
	)

	utils.Encabezado("Juego de Adivina el numero!", 50)

	alias = utils.LeerTexto("Ingresa tu alias")
	utils.Linea(50)
	jugar(secreto, alias, num)


}

func jugar(secreto int, alias string, num int) {
	var attemps int = 0
	for num!=secreto {
		attemps++
		if attemps > 3 {
			utils.Linea(50)
			fmt.Printf("El jugador '%s' ha perdido por limite de intentos, el numero era: %d\n", alias, secreto)
			utils.Linea(50)
			break
		}

		num = utils.LeerInt("Ingresa tu numero")

		if num < secreto {
			fmt.Printf("'%s' su numero es menor que el secreto\n", strings.ToUpper(alias))
		} else if num > secreto {
			fmt.Printf("'%s' su numero es mayor que el secreto\n", strings.ToUpper(alias))
		} else {
			utils.Linea(50)
			fmt.Printf("%s has ganado con el numero %d\n", strings.ToUpper(alias), num)
			utils.Linea(50)
		}
	}
}