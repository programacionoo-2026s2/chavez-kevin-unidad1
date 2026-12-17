# Bitácora de aprendizaje · Unidad 1

## 2026-12-17 · 08-autonomo (biblioteca con métodos y receptores)

- **Qué aprendí:** a pasar las operaciones de un diagrama de clases a métodos de Go y a elegir el receptor. Los que cambian datos (`Prestar`, `Devolver`, `Agregar`) van con puntero; los que solo leen (`String`, `Disponibles`) van por valor.
- **Lo más importante:** `Buscar` tiene que recorrer con índice y devolver `&b.Libros[i]`. Si devolviera la dirección de la variable del `range`, prestaría una copia y la biblioteca no se enteraría.
- **Errores centinela:** con `errors.Is(err, ErrNoEncontrado)` compruebo qué error salió, en vez de comparar el texto del mensaje.

## 2026-12-17 · 07-tarea1 (socios con structs, punteros y map)

- **Qué aprendí:** que una función que recibe `Socio` trabaja con una copia y una que recibe `*Socio` cambia el original, y que en `for _, s := range` la variable `s` también es una copia, así que para modificar el slice hay que usar `socios[i]`.
- **Error que provoqué:** `porID[2].Activo = false` no compila (`cannot assign to struct field porID[2].Activo in map`). Para cambiar un struct dentro de un map hay que sacarlo, cambiarlo y volver a guardarlo.
- **Cambio en el repo:** el club "Gophers UIDE" estaba en `07-tarea1`; lo moví a `07-club` con `git mv` para dejar esta carpeta con los tres archivos que pide la tarea.

## 2026-12-17 · 06-tarea1 (ventas por categoría con un map de slices)

- **Qué aprendí:** a agrupar datos con `map[string][]float64`. `ventas[c] = append(ventas[c], montos[i])` funciona aunque la categoría no exista, porque el map devuelve un slice `nil` y `append` crea uno nuevo.
- **Lo más importante:** el orden de un map es aleatorio, por eso ordené las claves con `sort.Strings` antes de imprimir. Y `recargar` cambió `ventas["Aseo"]` sin devolver nada, porque el slice que recibe apunta al mismo arreglo que el del map.
- **Cambio en el repo:** el inventario de la librería estaba en `06-tarea1`; lo moví a `06-inventario` con `git mv` para dejar esta carpeta con los tres archivos que pide la tarea.

## 2026-12-16 · 08-tarea1 (diagrama de clases G2 en PlantUML)

- **Qué aprendí:** a pasar el diseño de Go a un diagrama de clases UML. Cada struct es una clase, cada interfaz de Go es un `interface` y los tipos con valores fijos (`EstadoOperacion` y `TipoMovimiento`) son enumeraciones. Los campos que guardan el ID de otro struct (`SKU` en `Lote`, `LoteID` y `ReservaID` en `Movimiento`) no van como atributo, sino como una relación con multiplicidad en los dos extremos.
- **Lo más importante:** Go no tiene herencia, así que no se usa la flecha `--|>`. Una interfaz se cumple con solo tener sus métodos, y eso se dibuja como realización (`..|>`): `PoliticaFIFO` y `PoliticaFEFO` cumplen `LotPolicy` con `ChooseLot`. Y el slice `Eventos []EventoOutbox` es una composición (`*--`), porque los eventos son parte de la `Outbox` y no existen sin ella.
- **Decisión que tomamos:** `CitaID` en `Reserva` se quedó como atributo y no como relación, porque la cita es del módulo G1 y no hay clase `Cita` en nuestro diagrama. La relación `Reserva`–`Movimiento` lleva `0..1` porque una entrada o una merma no vienen de ninguna reserva.

## 2026-12-15 · 07-taller1 (structs, copia y puntero)

- **Qué aprendí:** a definir structs (`Autor` y `Libro`) y a crear valores de dos formas: con nombres de campo, donde puedo omitir campos y quedan en su valor cero, y de forma posicional, donde tengo que dar todos en orden. También que `%+v` imprime el struct con el nombre de cada campo.
- **Lo más importante:** cuando paso un struct a una función, Go le da una copia. Por eso `aplicarDescuentoCopia(l2, 20)` no cambió el precio (siguió en 25), y `aplicarDescuento(&l2, 20)`, que recibe un puntero, sí lo bajó a 20.
- **Error que provoqué:** al quitar el `&`, Go no compiló y dijo `cannot use l2 (variable of struct type Libro) as *Libro value in argument to aplicarDescuento`. El compilador no deja mandar un `Libro` donde se espera un `*Libro`.

## 2026-12-10 · 04-taller2 (calculadora de línea de comandos)

- **Qué aprendí:** a usar `switch` con declaración corta (`switch op := os.Args[2]; op {`) y un `case` con dos valores (`case "x", "*":`). También que los mensajes de error van a stderr con `fmt.Fprintln(os.Stderr, ...)` y que el código de salida con `os.Exit` le dice a la terminal si el programa salió bien (0) o no.
- **Error que tuve:** al probar con `go run . 5 +`, `echo $LASTEXITCODE` me mostró `1` y no `2`. Era porque PowerShell ve el código de salida de `go`, no el de mi programa. Compilando con `go build -o calc.exe .` y ejecutando `.\calc.exe` ya salió el `2` correcto.
- **Algo que me sorprendió:** sin la comprobación de `b == 0`, Go no se cae al dividir entre cero con `float64`, sino que imprime `+Inf`. Por eso hay que revisar antes de dividir. Y en PowerShell el `*` sin comillas sí llega al programa, pero en Git Bash se reemplaza por los nombres de los archivos.

## 2026-12-09 · 06-inventario (inventario con slices y maps)

- **Qué aprendí:** cuando un slice llena su capacidad, `append` crea un arreglo nuevo más grande (pasó de cap 4 a cap 8), y la forma comma-ok (`v, ok := m[k]`) sirve para saber si una clave existe en un map.
- **Algo que me sorprendió:** `titulos[:2]` no copia los datos, comparte el mismo arreglo, así que cambiar uno cambia el otro. Para tener una copia independiente hay que usar `make` y `copy`.
