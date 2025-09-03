"""
Diccionario de datos de empleado
"""
from utilidades import *
from typing import Dict, Any

def main():
    empleado: Dict[str, Any] = {
        'ci': '31268064',
        'nombre': 'Andres',
        'apellido': 'Arevalo',
        'edad': 20,
        'sueldo': 1245.56,
    }

    encabezado('Datos del empleado', 42)
    for k, v in empleado.items():
        if isinstance(v, int):
            print(f"{k.upper()}: {v} años")
        else:
            print(f"{k.upper()}: {v}")


main()