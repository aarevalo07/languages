/* 
Calculadora de indice de masa corporal

conectores && || !
*/

import 'dart:math' as math;
import './utils.dart' as utils;

void main() {
  // variables
  double peso;
  double altura;
  double imc;

  utils.encabezado(50, 'Calculadora indice de masa corporal');

  peso = utils.leerNumDecimal('Ingrese el peso (Kg)');
  altura = utils.leerNumDecimal('Ingrese la altura (Mts)');
  imc = calcIMC(peso, altura);

  utils.linea(50);
  print('Su indice de masa corporal es ${imc.toStringAsFixed(2)} - ${categoriaIMC(imc).toUpperCase()}');
  utils.linea(50);
}

double calcIMC(double peso, double altura) {
  return peso / math.pow(altura, 2);
}

String categoriaIMC(double imc) {
  if (imc < 18.5) {
    return 'Bajo peso';
  } else if (imc >= 18.5 && imc < 24.9) {
    return 'Peso normal';
  } else if (imc >= 24.9 && imc < 29.9) {
    return 'Sobrepeso';
  } else {
    return 'Se saltó la vida';
  }
}
