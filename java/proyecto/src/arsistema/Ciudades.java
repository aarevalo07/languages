package arsistema;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

public class Ciudades {
    public static void main(String[] args) {
        List<String> ciudades = new ArrayList<>();
        String ciudad = "";
        final int nroCiudades = 5;

        Utils.encabezado("ingreso de ciudades", 50);
        for (int i = 0; i < nroCiudades; i++) {
            ciudad = Utils.leerText("Ingrese la ciudad #" + (i + 1), "ciudad"); // .toUpperCase() para validar orden con
                                                                                // mayusculas
            ciudades.add(ciudad);
        }

        verCiudades(ciudades, "ver ciudades", 50);
        ciudades.sort(Comparator.naturalOrder());
        verCiudades(ciudades, "ver ciudades ASC", 50);
        ciudades.sort(Comparator.reverseOrder());
        verCiudades(ciudades, "ver ciudades DESC", 50);

    }

    public static void verCiudades(List<String> ciudades, String enunciado, int largo) {
        Utils.encabezado(enunciado, largo);
        ciudades
                .stream()
                .forEach((ciudad) -> System.out.println("La ciudad es " + ciudad.toUpperCase()));
    }
}
