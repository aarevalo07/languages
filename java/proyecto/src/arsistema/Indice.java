package arsistema;

public class Indice {
    public static void main(String[] args) {
        double peso = 0, altura = 0, imc = 0;

        Utils.encabezado("Calculadora de Indice de Masa Corporal", 60);

        peso = Utils.leerDb("Ingrese su peso");
        altura = Utils.leerDb("Ingrese su altura");

        imc = calcularIMC(peso, altura);

        Utils.linea(60);
        System.out.printf("Su indice es de %.2f usted se encuentra con (%s) %n", imc, categoriaIMC(imc).toUpperCase());
        Utils.linea(60);
    }

    public static double calcularIMC(double peso, double altura) {
        return peso / Math.pow(altura, 2);
    }

    public static String categoriaIMC(double imc) {
        if (imc < 18.5) {
            return "bajo peso";
        } else if (imc >= 18.5 & imc < 24.9) {
            return "peso promedio";
        } else if (imc >= 24.9 & imc < 29.9) {
            return "sobre peso";
        } else {
            return "obesidad";
        }
    }
}
