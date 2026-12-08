// Paquete errores: aquí están todos los errores del sistema.
//
// MANEJO DE ERRORES (Etapa 2). En Go las funciones devuelven un error y
// quien las llama decide qué hacer. Hay dos clases de errores:
//   - Errores simples (variables Err...): se comparan con errors.Is.
//   - Un error con datos (ErrStockInsuficiente): se lee con errors.As.
//
// Los demás paquetes agregan contexto con fmt.Errorf("...: %w", err);
// el %w conserva el error original para poder identificarlo después.
package errores

import (
	"errors"
	"fmt"
)

// Errores de clientes, carrito y productos.
var (
	ErrNombreVacio          = errors.New("el nombre no puede estar vacío")
	ErrCedulaInvalida       = errors.New("la cédula debe tener 10 dígitos numéricos")
	ErrCorreoInvalido       = errors.New("el correo no es válido")
	ErrCantidadInvalida     = errors.New("la cantidad debe ser mayor que cero")
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
	ErrCarritoVacio         = errors.New("el carrito está vacío")
)

// Errores de pedidos y pagos.
var (
	ErrTransicionInvalida  = errors.New("cambio de estado no permitido")
	ErrPedidoNoPendiente   = errors.New("el pedido ya no está pendiente de pago")
	ErrMetodoPagoInvalido  = errors.New("método de pago no válido")
	ErrTarjetaInvalida     = errors.New("el número de tarjeta debe tener 16 dígitos")
	ErrComprobanteInvalido = errors.New("el comprobante debe tener al menos 6 caracteres")
	ErrMontoInsuficiente   = errors.New("el dinero recibido no cubre el total")
)

// ErrStockInsuficiente es un error con datos: dice qué producto falló,
// cuántas unidades se pidieron y cuántas hay. Se lee con errors.As.
type ErrStockInsuficiente struct {
	Producto   string
	Solicitado int
	Disponible int
}

// Error hace que ErrStockInsuficiente cumpla la interfaz error.
func (e *ErrStockInsuficiente) Error() string {
	return fmt.Sprintf("stock insuficiente de %q: se pidieron %d y hay %d",
		e.Producto, e.Solicitado, e.Disponible)
}
