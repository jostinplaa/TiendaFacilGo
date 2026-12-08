// Paquete modelo: define las entidades del dominio, contratos base (interfaces)
// y errores tipados para toda la aplicación TiendaFácil.
//
// En esta Etapa 2 (POO), los atributos internos de las estructuras están
// encapsulados (en minúscula, no exportados) para impedir modificaciones
// directas que rompan las reglas del negocio (precios negativos, stock
// negativo o cambios ilegales en el estado de un pedido).
package modelo

import (
	"errors"
	"fmt"
)

// Errores centinela compartidos en el dominio.
// Permiten verificar fallos concretos con errors.Is sin depender de cadenas de texto.
var (
	ErrCodigoInvalido       = errors.New("el código no puede estar vacío")
	ErrNombreInvalido       = errors.New("el nombre no puede estar vacío")
	ErrCategoriaInvalida    = errors.New("la categoría no puede estar vacía")
	ErrPrecioInvalido       = errors.New("el precio debe ser mayor a cero")
	ErrStockNegativo        = errors.New("el stock no puede ser negativo")
	ErrStockInsuficiente    = errors.New("stock insuficiente para completar la operación")
	ErrCantidadInvalida     = errors.New("la cantidad debe ser mayor a cero")
	ErrCedulaInvalida       = errors.New("la cédula debe tener exactamente 10 dígitos numéricos")
	ErrCorreoInvalido       = errors.New("el correo electrónico no tiene un formato válido")
	ErrCarritoVacio         = errors.New("no se puede procesar un carrito vacío")
	ErrNumeroPedidoInvalido = errors.New("el número de pedido debe ser mayor a cero")
	ErrTotalInvalido        = errors.New("el total del pedido no puede ser negativo")
	ErrPedidoYaPagado       = errors.New("el pedido ya fue pagado previamente")
	ErrPedidoCancelado      = errors.New("no se puede operar sobre un pedido cancelado")
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
	ErrProductoDuplicado    = errors.New("ya existe un producto con ese código")
	ErrDescuentoInvalido    = errors.New("el porcentaje de descuento debe estar entre 0 y 100")
	ErrMetodoPagoInvalido   = errors.New("método de pago no soportado")
	ErrDatoPagoInvalido     = errors.New("el dato o comprobante de pago no es válido")
	ErrMontoInvalido        = errors.New("el monto del pago es inválido o insuficiente")
)

// ErrorNegocio representa un error contextualizado del dominio de TiendaFácil.
// Implementa la interfaz estándar error y el método Unwrap para integrarse con
// errors.Is y errors.As.
type ErrorNegocio struct {
	Modulo    string
	Operacion string
	Detalle   string
	Causa     error
}

// Error formatea el mensaje legible del error incluyendo su causa subyacente si existe.
func (e *ErrorNegocio) Error() string {
	if e.Causa != nil {
		return fmt.Sprintf("[%s.%s] %s: %v", e.Modulo, e.Operacion, e.Detalle, e.Causa)
	}
	return fmt.Sprintf("[%s.%s] %s", e.Modulo, e.Operacion, e.Detalle)
}

// Unwrap expone el error envuelto para permitir comparaciones con errors.Is/As.
func (e *ErrorNegocio) Unwrap() error {
	return e.Causa
}

// NuevoErrorNegocio construye un ErrorNegocio con contexto de módulo y operación.
func NuevoErrorNegocio(modulo, operacion, detalle string, causa error) error {
	return &ErrorNegocio{
		Modulo:    modulo,
		Operacion: operacion,
		Detalle:   detalle,
		Causa:     causa,
	}
}
