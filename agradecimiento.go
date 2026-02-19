package agradecimientos

import (
	"errors"
	"fmt"
	"math/rand"
)

// Función que graba en "mensaje" y no imprime
func DecirHola(nombre string) (string, error) {
	if nombre == "" {
		return "", errors.New("Nombre vacío")
	}

	mensaje := fmt.Sprintf(DevuelvoSaludo(), nombre)
	return mensaje, nil
}

// Devuelve uno de varios formatos de saludo. Se mensaje devuelto se lsecciona de dorma aleatoria
func DevuelvoSaludo() string {
	// Slcie con formatos de mensajes
	formatos := []string{
		"¡Hola!, %v ¡Bienvendio!",
		"¡Qué bueno verte %v",
		"Saludos y adiós %v",
	}

	// Devuelto un formato de mensar de forma aletoaria
	return formatos[rand.Intn(len(formatos))]
}

// Slice de nombre y devuelve un mapa con nombres y errror
func HolaVarias(nombres []string) (map[string]string, error) {
	mensajes := make(map[string]string)

	//Itero sobre los nombre añadiendo un saludo en cada unoconst
	for _, nombre := range nombres {
		mensaje, err := DecirHola(nombre)

		if err != nil { // Devuelve un mensaje vacío "nil" y el número de error
			return nil, err
		}
		mensajes[nombre] = mensaje
	}
	return mensajes, nil
}
