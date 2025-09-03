package arsistema;

import java.util.HashMap;

public class Empleado {
    public static void main(String[] args) {
        // Declara un mapa de empleado
        HashMap<String, String> empleado = new HashMap<>();

        empleado.put("cedula", "31.268.064");
        empleado.put("nombre", "Andres");
        empleado.put("apellido", "Arevalo");
        empleado.put("edad", "20");
        empleado.put("sueldo", "1134.99");

        Utils.encabezado("datos del empleado", 50);
        for (String clave : empleado.keySet()) {
            System.out.printf("%s: %s %n", clave.toUpperCase(), empleado.get(clave).toUpperCase());
        }
    }
}
