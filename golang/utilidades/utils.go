package utils

import (
	"fmt"
	"strings"
)

func centrar(palabra string, largo int) string {
	centro := (largo - len(palabra)) / 2
	return strings.Repeat(" ", centro) + palabra
}

func Linea(cant int) {
	fmt.Println(strings.Repeat("═", cant))
}

func Encabezado(oracion string, long int) {
	Linea(long)
	fmt.Println(strings.ToUpper(centrar(oracion, long)))
	Linea(long)
}

func LeerInt(s string) int {
	var numero int
	// fmt.Print("Ingrese el " + s + " numero: ")
	fmt.Print(s + ": ")
	fmt.Scanln(&numero)
	return numero
}

func LeerFloat(s string) float64 {
	var numero float64
	fmt.Print(s + ": ")
	fmt.Scanln(&numero)
	return numero
}

func LeerTexto(msj string) string {
	var text string
	fmt.Print(msj + ": ")
	fmt.Scanln(&text)
	return text
}

func Piramide(long int, longLinea int) {
	for i := 1; i < long+2; i++ {
		if i < long {
			fmt.Println(centrar(strings.Repeat(" ", long-i)+hojas("/", i)+hojas(`\`, i)+strings.Repeat(" ", long-i), 50))
		} else {
			fmt.Println(centrar("||", 50))
		}
	}
}

func hojas(s string, rango int) string {
	return strings.Repeat(s, rango)
}
