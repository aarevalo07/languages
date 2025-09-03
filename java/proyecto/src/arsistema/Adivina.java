package arsistema;

import java.util.Random;

public class Adivina {
    public static Random random = new Random();

    public static void main(String[] args) {
        // Declarar variables
        int secreto = random.nextInt(20) + 1;
        int num = 0;
        String alias = "";

        Utils.encabezado("Juego de Adivina el Numero!", 50);

        alias = Utils.leerText("Ingrese tu alias", "alias");
        Utils.linea(50);
        jugar(secreto, num, alias);
    }

    public static void jugar(int secreto, int num, String alias) {
        int intentos = 1;
        String pista = "";
        while (secreto != num) {
            if (intentos < 4) {
                num = Utils.leerInt("Ingrese su numero");
                if (num < secreto) {
                    pista = "Su numero es menor que el secreto";
                } else if (num > secreto) {
                    pista = "Su numero es mayor que el secreto";
                } else {
                    pista = "Felicitaciones has ganado chaval";
                    Utils.linea(50);
                }
                System.out.printf("%s, %s%n", alias.toUpperCase(), pista);
            } else {
                Utils.linea(50);
                System.out.printf("Se le acabaron los intentos al jugador %s, el numero era: %d%n", alias, secreto);
                Utils.linea(50);
                break;
            }
            intentos++;
        }
    }
}
