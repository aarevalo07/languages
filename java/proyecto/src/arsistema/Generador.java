package arsistema;

public class Generador {
    public static void main(String[] args) {
        // Declarar variables
        int num = 0;
        int inicio, fin;

        Utils.encabezado("Generador de tabla de multiplicar", 50);

        num = Utils.leerInt("Generar tabla del #");
        Utils.encabezado("Tabla de multiplicar del numero " + num, 50);
        tablaMult(num);

        Utils.encabezado("generar rango de tablas", 50);
        inicio = Utils.leerInt("Numero de inicio");
        fin = Utils.leerInt("Numero final");
        Utils.encabezado("tablas de multiplicar del " + inicio + " al " + fin, 50);
        tablasMultRango(inicio, fin);

    }

    public static void tablaMult(int num) {
        for (int i = 1; i <= 10; i++) {
            System.out.printf("%d x %-2d = %d%n", num, i, producto(num, i));
        }
        Utils.linea(50);
    }
    
    public static int producto(int a, int b) {
        return a * b;
    }

    public static void tablasMultRango(int inicio, int fin) {
        for (int n = inicio; n <= fin; n++) {
            for (int i = 1; i <= 10; i++) {
                System.out.printf("%d x %-2d = %d%n", n, i, producto(n, i));
            }
            Utils.linea(50);
        }
    }
}
