# 07-tarea1 · Socios de un club con structs, punteros, slices y maps

Registra 3 socios (`Socio` con una `Direccion` anidada), los modifica por copia y por puntero, en un slice y en un `map[int]Socio`. Ejecutar: `go run .`

1. **Copia y puntero:** `suspenderCopia(socios[0])` recibe una copia del socio y la apaga, pero el original sigue en `true`. `suspender(&socios[0])` recibe la dirección del socio que está dentro del slice, así que cambia el original y queda en `false`.
2. **Recorrido con range:** en `for _, s := range socios`, `s` es una copia de cada socio, por eso sumarle 2 no tocó el slice y Mateo siguió en 25.50. Con `socios[i].Cuota += 2.00` cambio el elemento real del slice y pasa a 27.50.
3. **Struct en un map:** Go dio `.\socios.go:53:2: cannot assign to struct field porID[2].Activo in map`. Un map no deja modificar un campo del struct guardado; `porID[2]` solo devuelve una copia. Por eso saco la copia en `m`, la cambio y la vuelvo a guardar con `porID[2] = m`.
4. **Anidación y valor cero:** `%+v` muestra cada campo con su nombre y su valor cero: `ID:0`, textos vacíos, `Cuota:0` y `Activo:false`. `Dir` sale como `{Ciudad: Sector:}` porque un struct anidado también tiene valor cero (sus campos vacíos); no es un puntero `nil`, así que no hay error.
