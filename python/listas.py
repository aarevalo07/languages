"""listas en python
"""
from utilidades import encabezado, linea
from typing import List

def main():
    
    #declarar una lista de edades
    edades: List[int] = [21,17,15,25,27,21,20, 18, 14,17]
    linea(50)
    print(f'cantidad de edades es {len(edades)}')
    linea(50)
    print(f'La cuarta edad es {edades[1:4]}')
    linea(50)
    print(f"La penultima edad es {edades[-2]}")
    linea(50)

    encabezado("Leer lista de edades", 50)
    for edad in edades:
        print(f'La edad es: {edad}')

    encabezado("Leer lista de edades con indice", 50)
    for i,edad in enumerate(edades):
        print(f'La edad {i} es: {edad}')
    
    encabezado("Leer lista de edades en reversa", 50)
    for edad in reversed(edades):
        print(f'La edad es: {edad}')

    encabezado("Leer lista de edades ASC", 50)
    edades.sort()
    for edad in edades:
        print(f'La edad es: {edad}')

    encabezado("Leer lista de edades DESC", 50)
    edades.sort(reverse=True)
    for edad in edades:
        print(f'La edad es: {edad}')
    
    encabezado("Mayores de edad", 50)
    mayores = list(filter(lambda edad: edad >= 18, edades))
    for edad in mayores:
        print(f'La edad es: {edad}')

    encabezado("Menores de edad", 50)
    mayores = list(filter(lambda edad: edad < 18, edades))
    for edad in mayores:
        print(f'La edad es: {edad}')

    encabezado("edades unicas", 50)
    edades_u = set(edades)
    for edad in edades_u:
        print(f'La edad es: {edad}')



main()