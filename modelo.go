// Paquete modelo: aquí están los datos que usa toda la tienda.
//
// ENCAPSULACIÓN (Etapa 2): Cliente y Pedido tienen sus campos PRIVADOS
// (empiezan con minúscula). Solo se pueden crear con NuevoCliente y
// NuevoPedido, que validan los datos, y se leen con métodos (getters).
// Así no puede existir un cliente con cédula inválida ni un pedido que
// cambie de estado sin cumplir las reglas.
package modelo

import (
	"fmt"
	"strings"
	"tiendafacil/errores"
)

// Producto es algo que la tienda vende.
type Producto struct {
	Codigo    string
	Nombre    string
	Categoria string
	Precio    float64
	Stock     int
}

// ItemCarrito es un producto dentro del carrito, con la cantidad que se quiere comprar.
type ItemCarrito struct {
	Producto Producto
	Cantidad int
}

// EstadoPedido indica en qué paso está un pedido.
type EstadoPedido string

const (
	Pendiente EstadoPedido = "PENDIENTE"
	Pagado    EstadoPedido = "PAGADO"
)

// transiciones dice a qué estados puede pasar un pedido.
// Un pedido PAGADO ya no puede cambiar.
var transiciones = map[EstadoPedido][]EstadoPedido{
	Pendiente: {Pagado},
}

// ------------------------------------------------------------------ Cliente

// Cliente es la persona que compra. Sus datos son privados porque la cédula
// y el correo son datos personales que hay que proteger.
type Cliente struct {
	cedula string
	nombre string
	correo string
}

// NuevoCliente crea el cliente solo si los datos son válidos.
// Al validar aquí, todo Cliente que exista en el sistema es válido.
func NuevoCliente(cedula, nombre, correo string) (Cliente, error) {
	cedula = strings.TrimSpace(cedula)
	nombre = strings.TrimSpace(nombre)
	correo = strings.TrimSpace(correo)
	if nombre == "" {
		return Cliente{}, errores.ErrNombreVacio
	}
	if !cedulaValida(cedula) {
		return Cliente{}, errores.ErrCedulaInvalida
	}
	if !correoValido(correo) {
		return Cliente{}, errores.ErrCorreoInvalido
	}
	return Cliente{cedula: cedula, nombre: nombre, correo: correo}, nil
}

// Métodos para LEER los datos (getters). No existen métodos para cambiarlos.
func (c Cliente) Cedula() string { return c.cedula }
func (c Cliente) Nombre() string { return c.nombre }
func (c Cliente) Correo() string { return c.correo }

// CedulaOculta muestra solo los últimos 3 dígitos para no exponer el dato completo.
func (c Cliente) CedulaOculta() string {
	if len(c.cedula) != 10 {
		return ""
	}
	return strings.Repeat("*", 7) + c.cedula[7:]
}

// cedulaValida revisa que la cédula tenga 10 dígitos y que todos sean números.
func cedulaValida(cedula string) bool {
	if len(cedula) != 10 {
		return false
	}
	for _, letra := range cedula {
		if letra < '0' || letra > '9' {
			return false
		}
	}
	return true
}

// correoValido revisa de forma sencilla: algo@dominio.ext, sin espacios.
func correoValido(correo string) bool {
	if strings.Contains(correo, " ") {
		return false
	}
	partes := strings.Split(correo, "@")
	if len(partes) != 2 || partes[0] == "" {
		return false
	}
	punto := strings.LastIndex(partes[1], ".")
	return punto > 0 && punto < len(partes[1])-1
}

// ------------------------------------------------------------------- Pedido

// Pedido es la compra ya confirmada. Sus campos son privados: el estado solo
// puede cambiar con ConEstado, que revisa las reglas de transición.
type Pedido struct {
	numero  int
	cliente Cliente
	items   []ItemCarrito
	total   float64
	estado  EstadoPedido
}

// NuevoPedido arma un pedido en estado PENDIENTE. Guarda una COPIA de los
// items para que nadie pueda modificarlos desde afuera.
func NuevoPedido(numero int, cliente Cliente, items []ItemCarrito, total float64) (Pedido, error) {
	if len(items) == 0 {
		return Pedido{}, errores.ErrCarritoVacio
	}
	copia := make([]ItemCarrito, len(items))
	copy(copia, items)
	return Pedido{numero: numero, cliente: cliente, items: copia, total: total, estado: Pendiente}, nil
}

// Getters del pedido.
func (p Pedido) Numero() int          { return p.numero }
func (p Pedido) Cliente() Cliente     { return p.cliente }
func (p Pedido) Total() float64       { return p.total }
func (p Pedido) Estado() EstadoPedido { return p.estado }

// Items devuelve una copia de los productos del pedido (no la lista interna).
func (p Pedido) Items() []ItemCarrito {
	copia := make([]ItemCarrito, len(p.items))
	copy(copia, p.items)
	return copia
}

// ConEstado devuelve una COPIA del pedido con el nuevo estado, pero solo si
// el cambio está permitido (PENDIENTE -> PAGADO). El pedido original no cambia.
func (p Pedido) ConEstado(nuevo EstadoPedido) (Pedido, error) {
	permitido := false
	for _, e := range transiciones[p.estado] {
		if e == nuevo {
			permitido = true
		}
	}
	if !permitido {
		return p, fmt.Errorf("pedido %d, de %s a %s: %w",
			p.numero, p.estado, nuevo, errores.ErrTransicionInvalida)
	}
	p.estado = nuevo // p es una copia, porque el método recibe el pedido por valor
	return p, nil
}

// String hace que Pedido cumpla la interfaz fmt.Stringer (se imprime con Println).
func (p Pedido) String() string {
	return fmt.Sprintf("Pedido #%d de %s | %d producto(s) | total $%.2f | %s",
		p.numero, p.cliente.nombre, len(p.items), p.total, p.estado)
}
