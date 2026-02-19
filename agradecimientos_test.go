// Paaquete del archivo
package agradecimientos

// Importaciones
import (
	"regexp"  // Para expresiones regulares
	"testing" // Para hacer pruebas en Go
)

// Función de prueba para la función HOLA() que recibe un nombre y devuelve un saludo. OBLIGATORIO comenzar la función con "Test"
func TestHolaNombre(t *testing.T) {
	// Defino el nombre y espero encontrar el saludo
	// Praparo la prueba
	nombre := "Eustakio"

	// Configuro la búsqueda con una expresión regular
	// Creo expresión regular que busca el nombre dentro del mensaje
	// (regexp.Mustcompile) compila la expresión y falla si es inválida
	// \b -> Busca la palabra exacta
	require := regexp.MustCompile(`\b` + nombre + `\b`)

	// Invoco la función HOLA y catpruo su respuesta y error
	msg, err := DecirHola("Eustakio")

	// Comprobaciones .Si no lo encuentra dentro delmensaje. Si no lo encuentra y hay error. si hay error hago un FATAL y detengo el informor
	// %q - Imprime cadena entre comillas, y se muestran los espacios, etc. Escapa los caracteres
	// #%q - Imprime una cadena entre comillas y con format que da Go, útil para ver exactamente como está cosntruida la expresión.
	if !require.MatchString(msg) || err != nil {
		t.Fatalf(`DecirHola("nombre") = *%q* y *%v quiere coincidencia para %#q, nil`, msg, err, require)
	}
}

// Prueba para casos vacííos. Queiro vierficar el sistema "sepa quejarse"
func TestDecirHolaVacio(t *testing.T) {
	// Creo cebo vacío con la función DecirHola()
	msg, err := DecirHola(("Eustakio"))

	// Verifico que el mensaje devuelto esté vacío y que se devuelva un error
	if msg != "" || err == nil {
		t.Fatalf(`DecirHola("") = *%q* y %v, quiere mensaje vacío y error`, msg, err)
	}
}
