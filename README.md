# logs

Paquete Go pequeño y sin dependencias para el registro de logs con niveles.

Requiere Go 1.19 o posterior.

## Instalación

```sh
go get github.com/melvynmartinez861229/logs@latest
```

## Uso

```go
package main

import (
    "os"

    "github.com/melvynmartinez861229/logs"
)

func main() {
    log := logs.New(os.Stdout, logs.LevelInfo)

    log.Debugf("esto no se muestra")          // filtrado: DEBUG < INFO
    log.Infof("servidor escuchando en %s", ":8080")
    log.Warnf("cuidado con esto")
    log.Errorf("algo salió mal")
}
```

## API

| Símbolo | Descripción |
| --- | --- |
| `New(out io.Writer, level Level) *Logger` | Crea un logger que escribe en `out` y descarta entradas por debajo de `level`. |
| `(*Logger).SetLevel(level Level)` | Cambia el nivel mínimo en caliente. |
| `(*Logger).Enabled(level Level) bool` | Indica si un nivel se escribiría. |
| `(*Logger).Debugf/Infof/Warnf/Errorf(format string, args ...any)` | Escribe una entrada con formato. |
| `(*Logger).Store() *Store` | Devuelve el store donde se guardan las últimas entradas de cada nivel. |
| `Level`, `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError` | Niveles de severidad. |
| `ParseLevel(s string) (Level, error)` | Convierte `"debug"`, `"info"`, `"warn"`, `"error"` a `Level`, sin distinguir mayúsculas. |
| `Entry` | Entrada guardada: `Time time.Time`, `Level Level`, `Message string`. |
| `StoreCapacity` | Máximo de entradas guardadas por nivel: 256. |
| `NewStore() *Store` | Crea un store vacío e independiente del logger. |
| `(*Store).Add(e Entry)` | Guarda una entrada en el buffer circular de su nivel. |
| `(*Store).Last(level Level) []Entry` | Últimas entradas del nivel, de la más vieja a la más nueva. |
| `(*Store).Count(level Level) int` | Entradas guardadas del nivel (tope 256). |

Un `*Logger` nil descarta todas las entradas y un `*Store` nil se ignora, así que se pueden usar como valor cero seguro.

## Formato y saltos de línea

Cada entrada ocupa una línea (`fecha NIVEL mensaje`) y se entrega al `io.Writer` en una sola llamada a `Write`. Los saltos de línea de un mensaje se escriben como los textos `\n` y `\r`, para que un dato externo no pueda falsificar entradas; uno final se omite. El `Store` guarda el mensaje original.

## Store de las últimas 256 por nivel

El `Store` mantiene un buffer circular de 256 posiciones por cada nivel (Debug, Info, Warn, Error). El buffer de un nivel se crea con su primera entrada. Cada inserción es O(1) y, una vez que los buffers tienen tamaño suficiente, no reserva memoria; al llegar a 256, la entrada nueva sobrescribe la más vieja de ese nivel. `Last` devuelve una copia, así que leer cuesta más que escribir.

```go
import (
    "fmt"
    "os"
    "time"

    "github.com/melvynmartinez861229/logs"
)

func main() {
    log := logs.New(os.Stdout, logs.LevelInfo)
    log.Warnf("disco casi lleno")
    log.Warnf("sin conexión")

    for _, e := range log.Store().Last(logs.LevelWarn) {
        fmt.Printf("%s [%s] %s\n", e.Time.Format(time.RFC3339), e.Level, e.Message)
    }

    fmt.Println("warns guardados:", log.Store().Count(logs.LevelWarn))
}
```

También se puede usar un `Store` suelto, sin logger:

```go
s := logs.NewStore()
s.Add(logs.Entry{Level: logs.LevelError, Message: "fallo"})
```

Las entradas que el logger filtra por nivel no se guardan en el store.

## Ejemplo ejecutable

```sh
go run ./examples/basic
```

## Rendimiento

Medido con Go 1.27.5 en windows/amd64 (Ryzen 7 5700U), escribiendo a `io.Discard`:

| Caso | Tiempo | Allocs |
| --- | --- | --- |
| Entrada escrita con argumentos | 294 ns | 0 |
| Entrada escrita sin argumentos | 216 ns | 0 |
| Entrada filtrada | 3.4 ns | 0 |
| `Store().Last` con 256 entradas | 10 µs | 2 |

Los argumentos que no son constantes pueden reservar memoria al convertirse a `any` en el código que llama.

## Desarrollo

```sh
gofmt -l .
go vet ./...
go test -race ./...
go test -run '^$' -bench . -benchmem
```
