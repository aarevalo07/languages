package main

import (
	"fmt"
	"math"
	utils "module/utilidades"
	"strings"
)

func main() {
	var (
		peso float64
		altura float64
		imc float64
	)

	utils.Encabezado("calculadora 'indice masa corporal'", 50)

	peso = utils.LeerFloat("Indique el peso (Kg)")
	altura = utils.LeerFloat("Indique la altura (mts)")

	utils.Linea(50)
	imc = calcIMC(peso, altura)
	fmt.Printf("El indice de masa corporal es de %.2f - %v \n", imc, strings.ToUpper(catIMC(imc)))
	utils.Linea(50)
}

func calcIMC(peso float64, altura float64) float64 {
	return peso/math.Pow(altura,2)
}

func catIMC(imc float64) string {
	if imc<18.5 {
		return "Muerto de hambre!"
	} else if imc>=18.5 && imc<24.9 {
		return "Peso normal"
	} else if imc>=24.9 && imc<29.9 {
		return "Sobre el peso"
	} else {
		return "Peso lunar"
	}
}