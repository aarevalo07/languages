import * as utils from "./utilidades.js";

const main = () => {
    // Definir variables
    const ciudades = []
    const avisos = [
        'primera',
        'segunda',
        'tercera',
        'cuarta',
        'quinta',
        'sexta'
    ]
    let ciudad = ''
    const nroCiudades = 6

    utils.encabezado('ingreso de ciudades', 50)
    for (let i = 0; i < nroCiudades; i++) {
        ciudad = utils.leerTexto(`Ingresa la ${avisos[i]} ciudad: `, 'ciudad')
        ciudades.push(ciudad)
    }

    //ciudades.forEach((item, index) => console.log(`La ${avisos[index]} ciudad es ${item.toUpperCase()}`) )
    verCiudades(ciudades, 'mostrar ciudades', 50)
    
    verCiudades(ciudades.sort(), 'mostrar ciudades asc', 50)
    
    verCiudades(ciudades.sort((a,b) => b.localeCompare(a)), 'mostrar ciudades desc', 50)
}

const verCiudades = (ciudades, titulo='', largo=NaN) => {
    utils.encabezado(titulo, largo)
    ciudades.forEach((item) => console.log(`La ciudad es ${item.toUpperCase()}`) )
}


main()