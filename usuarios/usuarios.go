// Paquete usuarios: módulo 2, registra a los clientes.
package usuarios

import (
	"fmt"
	"tiendafacil/modelo"
)

// Registrar crea el cliente solo si los datos son válidos.
// Devuelve el cliente, o un error que explica qué dato está mal
// (Etapa 1 devolvía solo true/false). La validación de cédula (10 dígitos)
// y correo ahora está en modelo.NuevoCliente, para que sea imposible
// crear un cliente inválido desde cualquier parte del programa.
func Registrar(cedula, nombre, correo string) (modelo.Cliente, error) {
	cliente, err := modelo.NuevoCliente(cedula, nombre, correo)
	if err != nil {
		return modelo.Cliente{}, fmt.Errorf("registrar cliente: %w", err)
	}
	return cliente, nil
}
