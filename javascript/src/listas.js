/*
    ARRAYS DE DATOS EN JS
*/

import { encabezado, linea } from "./utilidades.js";

const main = () => {
    // Definir un array de edades
    const edades = [21,12,34,18,16,17,15,18,22]
    linea(50)
    console.log(`Cantidad de edades es ${edades.length}`)
    linea(50)
    // Agregar mas edades
    edades.push(22)
    edades.push(31)
    console.table(edades)
    edades.push(12)
    edades.push(20)
    console.table(edades)
    linea(50)
    console.log(`La tercera edad es ${edades[2]}`)
    linea(50)
    console.log(`La ultima edad es ${edades.at(-1)}`)

    encabezado("leer la lista edades", 50)
    for (const edad of edades) {
        console.log(`las edad es ${edad}`)
    }
    
    encabezado('leer la lista edades - ForEach',50)
    edades.forEach(edad => {
        console.log(`las edad es ${edad}`)
    });

    encabezado('Mayores de edad',50)
    //edades.filter((edad) => edad >= 18 ? console.log(`la edad es: ${edad}`): "hola mundo xd")
    edades
    .filter((edad) => edad >= 18)
    .forEach((edad) => console.log(`la edad es: ${edad}`))

    // (true-false) ? si es true : si es false
    encabezado('menores de edad',50)
    //edades.filter((edad) => edad < 18 ? console.log(`la edad es: ${edad}`): "hola mundo xd")
    //linea(20)
    edades
    .filter((edad) => edad < 18)
    .forEach((edad) => console.log(`la edad es: ${edad}`))

    encabezado('edades ordenadas asc', 50)
    edades
    .sort()
    .forEach((edad) => console.log(`edad: ${edad}`))
    
    encabezado('edades ordenadas desc', 50)
    edades
    .sort((a, b) => b - a)
    .forEach((edad) => console.log(`edad: ${edad}`))

    encabezado('edades unicas',50)
    // ════════════════════════════════════
    // const edadesUnicas = new Set(edades)
    // ════════════════════════════════════
    const edadesUnicas = new Set(edades)
    edadesUnicas.forEach((edad) => console.log(`La edad es: ${edad}`))
}

main()