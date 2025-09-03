package main

import (
	"fmt"
	utils "module/utilidades"
	"strings"
)

func main() {
	empleado := map[string]string{
		"ci":    "31.268.064",
		"name":  "Andres",
		"last":  "Arevalo",
		"cargo": "Desempleado",
		"dpto":  "Los Arales",
	}

	paisesYSusCapitales := []map[string]string{
		{"pais":"Argentina", "capital":"Buenos Aires"},
		{"pais":"Bolivia",   "capital":"Sucre"},
		{"pais":"Brasil",    "capital":"Brasilia"},
		{"pais":"Chile",     "capital":"Santiago"},
		{"pais":"Colombia",  "capital":"Bogotá"},
		{"pais":"Ecuador",   "capital":"Quito"},
		{"pais":"Guyana",    "capital":"Georgetown"},
		{"pais":"Paraguay",  "capital":"Asunción"},
		{"pais":"Perú",      "capital":"Lima"},
		{"pais":"Surinam",   "capital":"Paramaribo"},
		{"pais":"Uruguay",   "capital":"Montevideo"},
		{"pais":"Venezuela", "capital":"Caracas"},
	}

	utils.Encabezado("datos del empleado", 50)
	for key, value := range empleado {
		fmt.Printf("%5s: %-s\n", strings.ToUpper(key), value)
	}
	
	utils.Encabezado("Listado de paises", 50)
	fmt.Printf("%10s: %-14s\n", strings.ToUpper("Pais"), strings.ToUpper("Capital"))
	for _, pais := range paisesYSusCapitales {
		fmt.Printf("%10s: %-14s\n", pais["pais"], pais["pais"])
	}

}
