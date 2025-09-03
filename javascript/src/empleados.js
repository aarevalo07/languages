/* Datos del empleado */
import * as utils from './utilidades.js'

const main = () => {
    const empleado = {
        'Nombre': 'Andres',
        'Apellido': 'Andres',
        'CI': '31.268.000',
        'Sueldo': 2680.66,
        'Edad': 23
    }

    utils.encabezado('datos del empleado', 50)
    for (const key in empleado) {
        console.log(`${key.toUpperCase()}: ${empleado[key]}`)
    }
    
    // Convertir obj a JSON (texto plano)
    utils.linea(50)
    const empleadoJSON = JSON.stringify(empleado)
    console.log(`JSON: ${empleadoJSON}`)

    // Convertir un JSON a objeto de JS
    utils.linea(50)
    const empleadoObj = JSON.parse(empleadoJSON)
    for (const key in empleadoObj) {
        console.log(`${key.toUpperCase()}: ${empleadoObj[key]}`)
    }

}

main()