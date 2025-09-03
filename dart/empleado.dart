/* USO DE MAPAS */

import 'utils.dart';
import 'paises_suramerica.dart' as paises;

void main() {
  Map<String, dynamic> empleado = {
    'cedula': '31.268.064',
    'nombre': 'Andres',
    'apellido': 'Arevalo',
    'edad': 19,
    'sueldo': 1200.56,
  };

  for (var item in empleado.entries) {
    print('${item.key.toUpperCase()}: ${item.value},');
  }

  /* print('\nMapa: ${empleado}');
  print('\nMapa entry: ${empleado.entries}'); */

  encabezado(50, 'Listado de paises suramerica');
  var paisesSur = paises.paisesSurAmerica;

  for (var pais in paisesSur) {
    for (var item in pais.entries) {
      print('${item.key.toUpperCase()}: ${item.value},');
    }
    linea(50);
  }

  encabezado(50, 'Lista de paises ordenados descendentemente');
  paisesSur.sort((a, b) => b['pais'].toString().compareTo(a['pais'].toString()));

  for (var pais in paisesSur) {
    for (var item in pais.entries) {
      print('${item.key.toUpperCase()}: ${item.value},');
    }
    linea(50);
  }
}
