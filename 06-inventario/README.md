# 06-inventario · Inventario de una librería con slices y maps

**Estudiante:** Kevin Steven Chávez Reyes  
**Materia:** Programación Orientada a Objetos  
**Docente:** David Hernán Guevara Guevara

Programa en Go que gestiona el inventario de una librería ficticia: usa un **slice** para la lista de títulos y un **map** para el stock de cada título.

## Cómo ejecutarlo

```bash
cd 06-inventario
go run .
```

## Datos

| Título             | Stock |
|--------------------|-------|
| Cuentos de la luna | 12    |
| Atlas del mar      | 5     |
| Poemas del río     | 0     |
| Mapas antiguos     | 8     |

## Qué hace el programa

### Parte 1 · Slice de títulos
- Declara `var titulos []string` (slice nil) y agrega los cuatro títulos con un solo `append`.
- Los ordena con `sort.Strings` e imprime `len` y `cap`: **4 y 4**.
- Agrega "Jardines de papel": como la capacidad estaba llena, Go reserva un arreglo nuevo más grande y copia los datos. Queda en **len 5 y cap 8**.

### Parte 2 · Map de stock
- Crea `stock map[string]int` con los datos de la tabla.
- Consulta "Atlas del mar" con la forma comma-ok (`v, ok := stock[k]`), que devuelve 5.
- Consulta "Libro fantasma": `ok` es `false`, así que imprime `Libro fantasma no existe`. Sin `ok` se obtendría un 0 y no se sabría si el libro existe con stock 0 o si no existe.
- Suma 10 a "Atlas del mar" (queda en 15) y elimina "Poemas del río" con `delete`. `len(stock)` queda en **3**.

### Parte 3 · Alias y copia
- `primeros := titulos[:2]` comparte el mismo arreglo que `titulos`, así que cambiar `primeros[0]` también cambia `titulos[0]`.
- `independiente` se crea con `make` y se llena con `copy`, así que tiene su propio arreglo: cambiar `independiente[1]` **no** afecta `titulos[1]`.

## Salida obtenida

```
=== Parte 1: Slice de títulos ===
Títulos: [Atlas del mar Cuentos de la luna Mapas antiguos Poemas del río]
len: 4 cap: 4
Títulos: [Atlas del mar Cuentos de la luna Mapas antiguos Poemas del río Jardines de papel]
len: 5 cap: 8

=== Parte 2: Map de stock ===
Atlas del mar tiene 5 ejemplares
Libro fantasma no existe
len(stock): 3
Stock: map[Atlas del mar:15 Cuentos de la luna:12 Mapas antiguos:8]

=== Parte 3: Alias y copia ===
titulos[0]: MODIFICADO
primeros[0]: MODIFICADO
titulos[1]: Cuentos de la luna
independiente[1]: OTRO
```

## Archivos

- `inventario.go`: programa completo.
- `go.mod`: módulo `inventario`.
