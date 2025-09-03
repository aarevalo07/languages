/* USO DE LISTAS */
import 'utils.dart' as utils;

void main() {
  // Declarar una lista de edades
  List<int> edades = [21, 19, 23, 21, 19, 21, 17, 15, 25];
  utils.linea(40);
  print("Cantidad de edades: ${edades.length}");
  utils.linea(40);
  print('La tercera edad es ${edades[2]}');
  utils.linea(40);
  print('La ultima edad es ${edades.last}');
  utils.linea(40);

  utils.encabezado(40, 'leer lista edades - for clasico');

  for (var i = 0; i < edades.length; i++) {
    print('Edad ${i + 1}: ${edades[i]}');
  }

  utils.encabezado(40, 'leer lista edades - for in');

  for (var edad in edades) {
    print('La edad es ${edad}');
  }

  utils.encabezado(40, 'leer lista edades - forEach ');
  edades.forEach((edad) => print('La edad $edad tiene ${edad.bitLength} bits'));

  utils.encabezado(40, 'edades mayores de 18');
  edades
      .where((edad) => edad >= 21)
      .forEach((edad) => print('Edad >= 21: $edad'));

  // Otra forma
  utils.encabezado(40, 'edades mayores de 18x2');
  print('Los mayores de edad son ${edades.where((edad) => edad >= 21)}');

  utils.encabezado(40, 'ordenar edades en ascendente');
  edades.sort();
  edades.forEach((edad) => print('La edad es $edad'));

  utils.encabezado(40, 'ordenar edades en descendente');
  edades.sort((a, b) => b - a);
  edades.forEach((edad) => print('La edad es $edad'));

  utils.encabezado(40, 'ver edades unicas');
  edades.toSet().forEach((edad) => print('Las edad unica es: $edad'));
}
