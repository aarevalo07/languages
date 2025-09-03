package main

import (
	"fmt"
	utils "module/utilidades"
	"sort"
)

func main() {
	// Array de edades
	utils.Linea(50)

	edadesArr := [6]int{15, 20, 15, 17, 23}
	fmt.Println(edadesArr)
	fmt.Println("La cantidad de edadesArr es de: ", len(edadesArr))

	utils.Linea(50)

	edadesArr2 := [...]int{15, 20, 15, 17, 23} //Adapta el array a la cantidad de datos
	fmt.Println(edadesArr2)
	fmt.Println("La cantidad de edadesArr2 es de: ", len(edadesArr2))

	utils.Linea(50)

	edadesSli := []int{15, 20, 15, 17, 23}
	fmt.Println(edadesSli)
	fmt.Println("La cantidad de edadesSli es de: ", len(edadesSli))

	utils.Linea(50)

	edadesSli = append(edadesSli, 17, 0, -19)
	fmt.Println("Lista edades: ", edadesSli)

	utils.Linea(50)

	fmt.Println("La tercera edad es: ", edadesSli[2])

	utils.Linea(50)

	fmt.Println("La ultima edad es: ", edadesSli[len(edadesSli)-1])

	utils.Linea(50)

	fmt.Println("La penultima edad es: ", edadesSli[len(edadesSli)-2])


	utils.Encabezado("Leer lista de edades con 'for i'", 50)
	for i := 0; i < len(edadesSli); i++ {
		fmt.Printf("La edad %d es: %d\n", i, edadesSli[i])
	}
	
	utils.Encabezado("Leer lista de edades con 'for range'", 50)
	for index, edad := range edadesSli {
		fmt.Printf("La edad %d es: %d\n", index, edad)
	}
	
	utils.Encabezado("ordenar lista de edades con 'sort asc'", 50)
	sort.Ints(edadesSli)
	for index, edad := range edadesSli {
		fmt.Printf("La edad %d es: %d\n", index+1, edad)
	}
	
	utils.Encabezado("ordenar lista de edades con 'sort desc'", 50)
	sort.Sort(sort.Reverse(sort.IntSlice(edadesSli)))
	for index, edad := range edadesSli {
		fmt.Printf("La edad %d es: %d\n", index+1, edad)
	}

	utils.Encabezado("mayores de edad", 50)
	for index, edad := range edadesSli {
		if edad >= 18 {
			fmt.Printf("La edad #%d es mayor de edad, edad: %d \n", index+1, edad)
		}
	}
	utils.Encabezado("menores de edad", 50)
	for index, edad := range edadesSli {
		if edad < 18 && edad > 0 {
			fmt.Printf("La edad #%d es menor de edad, edad: %d \n", index+1, edad)
		}
	}
}
