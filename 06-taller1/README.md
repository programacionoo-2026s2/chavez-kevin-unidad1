# Taller 1 - Precio con descuento y consumo de combustible

## Descripción
Este taller tiene dos programas en Go, cada uno en su propia subcarpeta:

- `precio`: recibe un valor y una categoría por línea de comandos y muestra el total con descuento (A = 20 %, B y C = 10 %). Valida los argumentos y termina con un código de salida distinto según el error.
- `conversion`: calcula el consumo de combustible en km/L a partir de los kilómetros y los litros, convirtiendo `litros` de `int` a `float64` para poder dividir.

## Cómo ejecutar
Desde la carpeta `06-taller1`:

```powershell
go run ./precio <valor> <categoria>
go run ./conversion
```

`go run` muestra el código real como `exit status N`, pero él mismo termina con código 1. Para ver el código de salida exacto en `$LASTEXITCODE`, se compila primero y se ejecuta el `.exe`:

```powershell
go build -o precio.exe ./precio
.\precio.exe 120 D
$LASTEXITCODE
```

## Códigos de salida de `precio`

| Código | Significado |
|--------|-------------|
| 0 | Ejecución correcta |
| 1 | Valor inválido (no numérico o menor o igual a 0) |
| 2 | Cantidad de argumentos incorrecta |
| 3 | Categoría desconocida |

## Pruebas realizadas

### `precio`

```text
> go run ./precio 250 A
200.00
código: 0

> go run ./precio 80 C
72.00
código: 0

> go run ./precio 120 D
categoria "D" desconocida
código: 3

> go run ./precio -5 A
valor invalido
código: 1
```

### `conversion`

```text
> go run ./conversion
consumo: 2135.01 km/L (Toyota)
```
