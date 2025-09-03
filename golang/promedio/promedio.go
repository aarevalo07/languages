package main

import (
	"fmt"
	utils "module/utilidades"
	"strconv"
)

func main() {
	const nPers int = 6
	var (
		estatura float64
		sumatoria float64
		promedio float64
	)
	
	for i := 0; i < nPers; i++ {
		estatura = utils.LeerFloat("Ingresa la estatura #"+ strconv.Itoa(i+1))
		sumatoria += estatura
	}

	promedio = sumatoria/float64(nPers)
	fmt.Printf("El promedio de las estaturas es de %.2fmts", promedio)
	
}