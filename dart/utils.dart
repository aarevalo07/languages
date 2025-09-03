/* 
Funciones de utilidad
*/

import 'dart:io';

void linea(int n) {
  print('═' * n);
}

String centrado(String tit, int largo) {
  int relleno = ((largo - tit.length) ~/ 2);
  return ' ' * relleno + tit;
}

void encabezado(int n, String salida) {
  // puedo cambiar a var por String
  linea(n);
  print(centrado(salida, n).toUpperCase());
  linea(n);
}

int leerNumEntero(String msj) {
  int num;

  while (true) {
    try {
      stdout.write('$msj: ');
      num = int.parse(stdin.readLineSync().toString());
      return num;
    } catch (e) {
      /* print(e.toString()); */
      print('Debe ingresar un NUMERO...');
    }
  }
}

double leerNumDecimal(String msj) {
  double num;
  while (true) {
    try {
      stdout.write('$msj: ');
      num = double.parse(stdin.readLineSync().toString());
      return num;
    } catch (e) {
      print('Debe ingresar un NUMERO...');
    }
  }
}

int sumar(List<int> num) {
  return num.reduce((suma, n) => suma + n);
}

String leerString(String msj, String aviso) {
  String text = '';

  while (true) {
    stdout.write('$msj: ');
    text = stdin.readLineSync().toString();

    if (text.trim().isNotEmpty) {
      return text.trim();
    } else {
      print('Debe escribir $aviso...');
    }
  }
}
