package arsistema;

import java.util.Arrays;
import java.util.Scanner;

public class Utils {
    public static Scanner teclado = new Scanner(System.in);

    public static void linea(int n) {
        System.out.println("═".repeat(n));
    }

    public static String centrado(String text, int large) {
        int relleno = (large - text.length()) / 2;
        return " ".repeat(relleno) + text;
    }

    public static void encabezado(String txt, int n) {
        linea(n);
        System.out.println(centrado(txt.toUpperCase(), n));
        linea(n);
    }

    public static int leerInt(String txt) {
        int num = 0;
        while (true) {
            try {
                System.out.print(txt + ": ");
                num = teclado.nextInt();
                return num;
            } catch (Exception e) {
                System.out.println("Debe ingresar un numero entero!");
                teclado.next();
            }
        }
    }

    public static double leerDb(String txt) {
        double num = 0;
        while (true) {
            try {
                System.out.print(txt + ": ");
                num = teclado.nextDouble();
                return num;
            } catch (Exception e) {
                System.out.println("Debe ingresar un numero decimal!");
                teclado.next();
            }
        }
    }

    public static String leerText(String msj, String aviso) {
        String text = "";

        while (true) {
            System.out.print(msj + ": ");
            text = teclado.nextLine().trim();
            if (!text.isEmpty()) {
                return text;
            } else {
                System.out.printf("Debe escribir su %s...%n", aviso);
            }
        }

    }

    public static int sumar(int... numeros) {
        return Arrays.stream(numeros).sum();
    }

}
