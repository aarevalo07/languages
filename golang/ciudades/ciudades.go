package main

import (
	"fmt"
	utils "module/utilidades"
	"sort"
	"strconv"
	"strings"
)

func main() {
	const nCiudades int = 6

	var (
		ciudades []string
		ciudad string
	)

	utils.Encabezado("Ingreso de ciudad", 50)
	for i := 0; i < nCiudades; i++ {
		ciudad = utils.LeerTexto("Ingrese la ciudad "+strconv.Itoa(i+1))
		ciudades = append(ciudades, ciudad)
	}

	sort.Strings(ciudades)
	mostrarCiudades(ciudades, "Listado de ciudades desc", 50)

	sort.Sort(sort.Reverse(sort.StringSlice(ciudades)))
	mostrarCiudades(ciudades, "Listado de ciudades asc", 50)
}

func mostrarCiudades(ciudades []string, titulo string, longitud int)  {
	utils.Encabezado(titulo, longitud)
	for _, item := range ciudades {
		fmt.Println("La ciudad es", strings.ToTitle(item))
	}
}