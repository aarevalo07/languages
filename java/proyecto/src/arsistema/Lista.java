package arsistema;

import java.util.Comparator;
import java.util.HashSet;
import java.util.List;

public class Lista {
    public static void main(String[] args) {
        // Declarar una lista de edades
        List<Integer> edades = List.of(21, 19, 23, 17, 21, 17, 14, 15, 25, 18, 15, 28);
        
        Utils.linea(50);
        System.out.println("Cantidad de edades es " + edades.size());
        Utils.linea(50);
        System.out.println("La tercera edad es " + edades.get(2));

        // Age 1980
        Utils.encabezado("Leer lista de edades con fori", 50);
        for (int i = 0; i < edades.size(); i++) {
            System.out.printf("La edad #%02d es %d%n", i + 1, edades.get(i));
        }

        // Age 2010
        Utils.encabezado("Leer lista de edades con forEach", 50);
        for (Integer edad : edades) {
            System.out.printf("La edad es %d%n", edad);
        }

        // Age 2025
        Utils.encabezado("Leer lista de edades con Stream", 50);
        edades.stream().forEach((edad) -> System.out.println("La edad es " + edad));

        //
        Utils.encabezado("Mayores de edad", 50);
        edades.stream().filter((edad) -> edad >= 18)
                .forEach((edad) -> System.out.println("los mayores de edad son " + edad));

        //
        Utils.encabezado("Menores de edad", 50);
        edades.stream().filter((edad) -> edad < 18)
                .forEach((edad) -> System.out.println("los mayores de edad son " + edad));

        //
        Utils.encabezado("Ordenar edades ASC", 50);
        edades
                .stream()
                .sorted()
                .forEach((edad) -> System.out.println("La edad es " + edad));

        //
        Utils.encabezado("Ordenar edades DESC", 50);
        edades
                .stream()
                .sorted(Comparator.reverseOrder())
                .forEach((edad) -> System.out.println("La edad es " + edad));

        //
        Utils.encabezado("Lista de edades unicas", 50);
        HashSet<Integer> edadesUnicas = new HashSet<>(edades);
        edadesUnicas.stream().forEach((edad) -> System.out.println("Las edad es "+edad));
















        Utils.linea(50);
        Utils.encabezado("Mayores de edad con ternas", 50);
        edades
                .stream()
                .forEach(
                        (edad) -> System.out.println("La persona es "
                                + (edad >= 18 ? "mayor de edad con " + edad : "menor de edad con " + edad)
                                + " años"));

        Utils.linea(50);

    }
}
