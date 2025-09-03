package arsistema;

// Ctrl + . anidar a un paquete
// F2 cambiar nombre de clase

public class Sumar {
    public static void main(String[] args) throws Exception {
        // Declarar Var
        int num1, num2, num3, num4;
        int suma = 0;

        Utils.encabezado("Sumar Numeros", 36);

        num1 = Utils.leerInt("Ingrese el primer numero");
        num2 = Utils.leerInt("Ingrese el segundo numero");
        num3 = Utils.leerInt("Ingrese el tercer numero");
        num4 = Utils.leerInt("Ingrese el cuarto numero");

        suma = Utils.sumar(num1, num2, num3, num4);

        Utils.linea(36);
        System.out.println("La suma es: "+suma);
        Utils.linea(36);
    }
}
