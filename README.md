# Saludos en Go #
Paquete de prueba para poder hacer pruebas. Es una forma simple de obtener saludos personales

## Instalación 
Ejecuta el siguiente comando para instalar el paquete:

```bash
go get -u github.com/rm-informatico/agradecimientos
```

## Uso
Ejempoo de cómo utilizar el paquete en el código:
```go
package main

import (
    "fmt"
    "github.com/rm-informatico/agradecimientos"
    )

    func main() {
    mensaje, err := agradecimientos.Hola("Pepe")
    
    if err != nil
    {
        fmt.Prinln("hay un error ", err)
    }

    fmt.Prinln (mensaje)

)
```

Este ejemplo importa el paquete [github.com/rm-informatico/agradecimientos] y llama a la función [Hola()] para obtener un saludo personalizado. Si ocurre un error se imprime un mensaje de error.