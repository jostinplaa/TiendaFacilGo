// Paquete usuarios: administra el registro y validación de clientes.
package usuarios

import (
	"fmt"
	"strings"
	"tiendafacil/modelo"
)

// RepositorioClientes define el contrato para almacenar y consultar clientes.
type RepositorioClientes interface {
	Registrar(cedula, nombre, correo string) (modelo.Cliente, error)
	BuscarPorCedula(cedula string) (modelo.Cliente, error)
	Listar() []modelo.Cliente
}

// RegistroClientes encapsula los clientes en un mapa indexado por cédula para
// búsquedas en O(1) y control de duplicados.
type RegistroClientes struct {
	clientes map[string]modelo.Cliente
}

// NuevoRegistroClientes inicializa el repositorio en memoria de clientes.
func NuevoRegistroClientes() *RegistroClientes {
	return &RegistroClientes{
		clientes: make(map[string]modelo.Cliente),
	}
}

// Registrar valida los datos del cliente y lo guarda si su cédula no existe.
func (r *RegistroClientes) Registrar(cedula, nombre, correo string) (modelo.Cliente, error) {
	cliente, err := Registrar(cedula, nombre, correo)
	if err != nil {
		return modelo.Cliente{}, err
	}
	if _, existe := r.clientes[cliente.Cedula()]; existe {
		return modelo.Cliente{}, modelo.NuevoErrorNegocio(
			"usuarios",
			"Registrar",
			fmt.Sprintf("la cédula %s ya está registrada", cliente.Cedula()),
			modelo.ErrProductoDuplicado,
		)
	}
	r.clientes[cliente.Cedula()] = cliente
	return cliente, nil
}

// BuscarPorCedula recupera un cliente registrado en tiempo constante O(1).
func (r *RegistroClientes) BuscarPorCedula(cedula string) (modelo.Cliente, error) {
	c, existe := r.clientes[strings.TrimSpace(cedula)]
	if !existe {
		return modelo.Cliente{}, modelo.NuevoErrorNegocio(
			"usuarios",
			"BuscarPorCedula",
			fmt.Sprintf("cédula %q no encontrada", cedula),
			modelo.ErrProductoNoEncontrado,
		)
	}
	return c, nil
}

// Listar devuelve una copia de todos los clientes registrados.
func (r *RegistroClientes) Listar() []modelo.Cliente {
	lista := make([]modelo.Cliente, 0, len(r.clientes))
	for _, c := range r.clientes {
		lista = append(lista, c)
	}
	return lista
}

// CedulaValida comprueba que la cédula tenga exactamente 10 dígitos numéricos.
func CedulaValida(cedula string) bool {
	cedula = strings.TrimSpace(cedula)
	if len(cedula) != 10 {
		return false
	}
	for _, ch := range cedula {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// CorreoValido verifica que el correo tenga un formato básico válido (usuario@dominio.ext).
func CorreoValido(correo string) bool {
	correo = strings.TrimSpace(correo)
	atIdx := strings.Index(correo, "@")
	dotIdx := strings.LastIndex(correo, ".")
	return atIdx > 0 && dotIdx > atIdx+1 && dotIdx < len(correo)-1
}

// Registrar crea un cliente validado mediante el constructor encapsulado del modelo.
func Registrar(cedula, nombre, correo string) (modelo.Cliente, error) {
	cliente, err := modelo.NuevoCliente(cedula, nombre, correo)
	if err != nil {
		return modelo.Cliente{}, modelo.NuevoErrorNegocio("usuarios", "Registrar", "datos inválidos del cliente", err)
	}
	return cliente, nil
}
