package arsistema;

public class Promedio {
    public static void main(String[] args) {
        // Declarar variables
        double altura = 0.0, prom = 0.0, sum = 0.0, mayorAltura = 0.0, menorAltura = 0.0;
        final int nPersonas = 6;

        Utils.encabezado("Ingreso de alturas", 50);
        // Entrada de datos
        for (int i = 0; i < nPersonas; i++) {
            altura = Utils.leerDb("Ingrese la altura #" + (i + 1));
            sum += altura;

            if (i == 0) {
                mayorAltura = altura;
                menorAltura = altura;
            }
            if (altura > mayorAltura) {
                mayorAltura = altura;
            }
            if (altura < menorAltura) {
                menorAltura = altura;
            }
        }

        prom = sum / nPersonas;
        Utils.linea(50);
        System.out.printf("El promedio de las alturas es de %.2fmts%n", prom);
        Utils.linea(50);
        System.out.printf("La mayor de las alturas es %.2fmts y la menor es %.2fmts%n", mayorAltura, menorAltura);
        Utils.linea(50);
    }
}
