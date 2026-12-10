# Bitácora de aprendizaje · Unidad 1

## 2026-12-10 · 04-taller2 (calculadora de línea de comandos)

- **Qué aprendí:** a usar `switch` con declaración corta (`switch op := os.Args[2]; op {`) y un `case` con dos valores (`case "x", "*":`). También que los mensajes de error van a stderr con `fmt.Fprintln(os.Stderr, ...)` y que el código de salida con `os.Exit` le dice a la terminal si el programa salió bien (0) o no.
- **Error que tuve:** al probar con `go run . 5 +`, `echo $LASTEXITCODE` me mostró `1` y no `2`. Era porque PowerShell ve el código de salida de `go`, no el de mi programa. Compilando con `go build -o calc.exe .` y ejecutando `.\calc.exe` ya salió el `2` correcto.
- **Algo que me sorprendió:** sin la comprobación de `b == 0`, Go no se cae al dividir entre cero con `float64`, sino que imprime `+Inf`. Por eso hay que revisar antes de dividir. Y en PowerShell el `*` sin comillas sí llega al programa, pero en Git Bash se reemplaza por los nombres de los archivos.

## 2026-12-09 · 06-tarea1 (inventario con slices y maps)

- **Qué aprendí:** cuando un slice llena su capacidad, `append` crea un arreglo nuevo más grande (pasó de cap 4 a cap 8), y la forma comma-ok (`v, ok := m[k]`) sirve para saber si una clave existe en un map.
- **Algo que me sorprendió:** `titulos[:2]` no copia los datos, comparte el mismo arreglo, así que cambiar uno cambia el otro. Para tener una copia independiente hay que usar `make` y `copy`.
