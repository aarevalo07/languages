// Coment
/* Coment */
import './utils.dart';

void main() {
  /* var salida = 'barca 4 - borusia 0 || Vardrid 0 - arsenal 3';
  int n = 70; */

  int num1;
  int num2;
  int num3;
  int num4;
  int sum = 0;

  encabezado(36, 'Sumar numeros');

  num1 = leerNumEntero('Ingresa el primer numero');
  num2 = leerNumEntero('Ingresa el segundo numero');
  num3 = leerNumEntero('Ingresa el tercer numero');
  num4 = leerNumEntero('Ingresa el cuarto numero');

  // List<int> lista;
  sum = sumar([num1, num2, num3, num4]);
  linea(36);
  print('La suma es: $sum');
  linea(36);
}
