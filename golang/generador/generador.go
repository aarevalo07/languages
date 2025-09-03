package main

import (
	"fmt"
	utils "module/utilidades"
	"strconv"
)

func main() {
	utils.Encabezado("Generador de Tablas de multiplicar", 50)
	numero := utils.LeerInt("Ingrese su numero")
	generarTabla(numero)

	utils.Linea(50)

	inicio := utils.LeerInt("Rango de inicio de la tabla")
	final := utils.LeerInt("Rango final de la tabla")
	
	utils.Encabezado("Tabla de multiplicar del "+strconv.Itoa(inicio)+" al "+strconv.Itoa(final), 50)
	
	rangoTablas(inicio, final)

}

func generarTabla(num int) {
	for i := 1; i < 11; i++ {
		fmt.Printf("%d x %-2d = %-d\n", num, i, producto(num, i))
	}
	
}

func producto(a,b int) int {
	return a*b
}

func rangoTablas(ini, fin int) {
	for i := ini; i <= fin; i++ {
		generarTabla(i)
		utils.Linea(50)
	}
}