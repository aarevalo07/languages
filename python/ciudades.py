"""
Programa para agregar una lista de ciudades
"""
from utilidades import *
from typing import List, Tuple

def main():
    ciudades: List[str] = []
    ciudad: str
    msj: Tuple[str, ...] = ('Primera', 'Segunda', 'Tercera', 'Cuarta', 'Quinta', 'Sexta')
    nro_ciudades: int = 6


    encabezado("ingreso de ciudades", 50)
    for i in range(nro_ciudades):
        ciudad = leerTexto(f"Ingrese la {msj[i]} ciudad", "nombre de la ciudad")
        ciudades.append(ciudad)

    mostrarCiudades(ciudades, 'ver ciudades', 50)

    mostrarCiudades(sorted(ciudades), 'ciudades ASC', 50)

    mostrarCiudades(sorted(ciudades, reverse=True), 'ciudades DESC', 50)

def mostrarCiudades(ciudades: List[str], titulo: str, longitud: int) -> None:
    encabezado(titulo, longitud)
    for item in ciudades:
        print(f"La ciudad es {item.capitalize()}")


main()
