// Paquete pagos: módulo 5, pagos simulados (no se cobra dinero real).
//
// INTERFACES (Etapa 2): en la planificación los métodos de pago iban en un
// mapa de funciones. Ahora se usa una INTERFAZ, MetodoPago: cualquier tipo
// que tenga los métodos Nombre, Validar y Procesar es un método de pago.
// Así Pagar funciona igual con tarjeta, transferencia o efectivo, y si mañana
// se agrega otro método (por ejemplo, billetera digital) Pagar no cambia.
package pagos

import (
	"fmt"
	"strings"
	"tiendafacil/errores"
	"tiendafacil/modelo"
)

// MetodoPago es la interfaz que cumplen todas las formas de pago.
type MetodoPago interface {
	Nombre() string
	Validar() error
	Procesar(monto float64) error
}

// ------------------------------------------------------------------ Tarjeta

// Tarjeta guarda el número en un campo privado (encapsulación).
type Tarjeta struct {
	numero  string
	titular string
}

// NuevaTarjeta quita los espacios del número y exige 16 dígitos.
func NuevaTarjeta(numero, titular string) (*Tarjeta, error) {
	t := &Tarjeta{numero: strings.ReplaceAll(numero, " ", ""), titular: strings.TrimSpace(titular)}
	if err := t.Validar(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tarjeta) Nombre() string { return "Tarjeta" }

// Validar revisa que el número tenga 16 dígitos y que haya un titular.
func (t *Tarjeta) Validar() error {
	if len(t.numero) != 16 {
		return errores.ErrTarjetaInvalida
	}
	for _, letra := range t.numero {
		if letra < '0' || letra > '9' {
			return errores.ErrTarjetaInvalida
		}
	}
	if t.titular == "" {
		return fmt.Errorf("titular de la tarjeta: %w", errores.ErrNombreVacio)
	}
	return nil
}

// Procesar simula el cobro (no se conecta a ningún banco).
func (t *Tarjeta) Procesar(monto float64) error {
	if monto <= 0 {
		return fmt.Errorf("monto %.2f: %w", monto, errores.ErrCantidadInvalida)
	}
	return nil
}

// Enmascarada muestra solo los últimos 4 dígitos.
func (t *Tarjeta) Enmascarada() string {
	return "**** **** **** " + t.numero[12:]
}

// ------------------------------------------------------------ Transferencia

// Transferencia se identifica con el número de comprobante.
type Transferencia struct {
	comprobante string
}

// NuevaTransferencia exige un comprobante de al menos 6 caracteres.
func NuevaTransferencia(comprobante string) (*Transferencia, error) {
	t := &Transferencia{comprobante: strings.TrimSpace(comprobante)}
	if err := t.Validar(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Transferencia) Nombre() string { return "Transferencia" }

func (t *Transferencia) Validar() error {
	if len(t.comprobante) < 6 {
		return errores.ErrComprobanteInvalido
	}
	return nil
}

func (t *Transferencia) Procesar(monto float64) error {
	if monto <= 0 {
		return fmt.Errorf("monto %.2f: %w", monto, errores.ErrCantidadInvalida)
	}
	return nil
}

// ------------------------------------------------------------------ Efectivo

// Efectivo guarda cuánto dinero entregó el cliente.
type Efectivo struct {
	recibido float64
}

// NuevoEfectivo crea un pago en efectivo con el dinero recibido.
func NuevoEfectivo(recibido float64) (*Efectivo, error) {
	e := &Efectivo{recibido: recibido}
	if err := e.Validar(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Efectivo) Nombre() string { return "Efectivo" }

func (e *Efectivo) Validar() error {
	if e.recibido <= 0 {
		return fmt.Errorf("dinero recibido: %w", errores.ErrCantidadInvalida)
	}
	return nil
}

// Procesar falla si el dinero entregado no alcanza para el total.
func (e *Efectivo) Procesar(monto float64) error {
	if e.recibido < monto {
		return fmt.Errorf("faltan $%.2f: %w", monto-e.recibido, errores.ErrMontoInsuficiente)
	}
	return nil
}

// Cambio calcula el vuelto.
func (e *Efectivo) Cambio(monto float64) float64 {
	return e.recibido - monto
}

// -------------------------------------------------------------------- Pagar

// Pagar cobra el pedido con el método indicado y devuelve una COPIA del
// pedido en estado PAGADO (el pedido original no cambia).
//
// Pasos, en este orden (si uno falla se devuelve el error y no se sigue):
//  1. El método de pago no puede ser nulo.
//  2. El pedido debe estar PENDIENTE (no se puede pagar dos veces).
//  3. Se valida el método (por ejemplo, que la tarjeta tenga 16 dígitos).
//  4. Se procesa el cobro por el total del pedido.
//  5. Se cambia el estado a PAGADO con ConEstado, que revisa la regla.
//
// Los errores se envuelven con %w para poder identificarlos con errors.Is.
func Pagar(pedido modelo.Pedido, metodo MetodoPago) (modelo.Pedido, error) {
	if metodo == nil {
		return pedido, errores.ErrMetodoPagoInvalido
	}
	if pedido.Estado() != modelo.Pendiente {
		return pedido, fmt.Errorf("pedido %d (%s): %w",
			pedido.Numero(), pedido.Estado(), errores.ErrPedidoNoPendiente)
	}
	if err := metodo.Validar(); err != nil {
		return pedido, fmt.Errorf("validar %s: %w", metodo.Nombre(), err)
	}
	if err := metodo.Procesar(pedido.Total()); err != nil {
		return pedido, fmt.Errorf("cobrar con %s: %w", metodo.Nombre(), err)
	}
	return pedido.ConEstado(modelo.Pagado)
}
