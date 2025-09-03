/* JUEGO DE ADIVINA EL NUMERO */

import './utils.dart' as utils;
import 'dart:math' as math;

void main(List<String> args) {
  // Declaracion de Var.
  int secreto = math.Random().nextInt(20) + 1;
  int num = 0;
  String alias;

  utils.encabezado(50, 'Adivina el numero');
  alias = utils.leerString('Ingresa tu alias', 'alias');
  utils.linea(50);

  play(num: num, secreto: secreto, alias: alias);
}

void play({required int secreto, required int num, required String alias}) {
  int intentos = 1;

  while (num != secreto) {
    if (intentos > 3) {
      utils.linea(50);
      print('${alias.toUpperCase()} ha perdido todos los intentos, el numero secreto era: $secreto');
      utils.linea(50);
      break;
    }
    
    num = utils.leerNumEntero('\nIngrese su numero a adivinar');

    if (num < secreto) {
      print('Su numero esta por debajo del numero secreto');
    } else if (num > secreto) {
      print('Su numero esta por encima del numero secreto');
    } else {
      utils.linea(50);
      print('El jugador ${alias.toUpperCase()} ha ganado con el numero $secreto');
      utils.linea(50);
    }
    intentos++;
  }
}

/* void play(int? secreto, int? num, String? alias}) {} */
