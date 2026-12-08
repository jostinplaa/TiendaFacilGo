package modelo

import (
	"fmt"
	"strings"
)

// Validable define un contrato común para cualquier entidad del sistema que
// deba garantizar la integridad de sus datos antes de ser procesada.
type Validable interface {
	Validar() error
}

// ValidarTodos verifica de forma polimórfica múltiples entidades que implementen
// Validable y retorna el primer error encontrado.
func ValidarTodos(entidades ...Validable) error {
	for _, entidad := range entidades {
		if entidad == nil {
			return NuevoErrorNegocio("modelo", "ValidarTodos", "entidad nula recibida", ErrNombreInvalido)
		}
		if err := entidad.Validar(); err != nil {
			return err
		}
	}
	return nil
}

// Producto representa un artículo en venta con sus atributos encapsulados.
// Ningún paquete externo puede modificar directamente Precio o Stock sin pasar
// por las validaciones de sus métodos.
type Producto struct {
	codigo    string
	nombre    string
	categoria string
	precio    float64
	stock     int
}

// NuevoProducto construye un Producto validando todas sus invariantes de negocio.
func NuevoProducto(codigo, nombre, categoria string, precio float64, stock int) (Producto, error) {
	p := Producto{
		codigo:    strings.TrimSpace(codigo),
		nombre:    strings.TrimSpace(nombre),
		categoria: strings.TrimSpace(categoria),
		precio:    precio,
		stock:     stock,
	}
	if err := p.Validar(); err != nil {
		return Producto{}, NuevoErrorNegocio("modelo", "NuevoProducto", "datos inválidos del producto", err)
	}
	return p, nil
}

// Validar verifica que el producto cumpla las reglas mínimas de integridad.
func (p Producto) Validar() error {
	if p.codigo == "" {
		return ErrCodigoInvalido
	}
	if p.nombre == "" {
		return ErrNombreInvalido
	}
	if p.categoria == "" {
		return ErrCategoriaInvalida
	}
	if p.precio <= 0 {
		return ErrPrecioInvalido
	}
	if p.stock < 0 {
		return ErrStockNegativo
	}
	return nil
}

// Codigo retorna el código único del producto.
func (p Producto) Codigo() string { return p.codigo }

// Nombre retorna el nombre descriptivo del producto.
func (p Producto) Nombre() string { return p.nombre }

// Categoria retorna la categoría comercial del producto.
func (p Producto) Categoria() string { return p.categoria }

// Precio retorna el precio unitario en dólares.
func (p Producto) Precio() float64 { return p.precio }

// Stock retorna las unidades disponibles en inventario.
func (p Producto) Stock() int { return p.stock }

// DescontarStock devuelve una copia del producto con el stock reducido,
// manteniendo la inmutabilidad del valor original y validando disponibilidad.
func (p Producto) DescontarStock(cantidad int) (Producto, error) {
	if cantidad <= 0 {
		return Producto{}, NuevoErrorNegocio("modelo", "DescontarStock", p.codigo, ErrCantidadInvalida)
	}
	if cantidad > p.stock {
		return Producto{}, NuevoErrorNegocio(
			"modelo",
			"DescontarStock",
			fmt.Sprintf("producto %s (%s): disponibles %d, solicitadas %d", p.codigo, p.nombre, p.stock, cantidad),
			ErrStockInsuficiente,
		)
	}
	copia := p
	copia.stock -= cantidad
	return copia, nil
}

// ConPrecio devuelve una copia del producto con un nuevo precio validado.
func (p Producto) ConPrecio(nuevoPrecio float64) (Producto, error) {
	if nuevoPrecio <= 0 {
		return Producto{}, NuevoErrorNegocio("modelo", "ConPrecio", p.codigo, ErrPrecioInvalido)
	}
	copia := p
	copia.precio = nuevoPrecio
	return copia, nil
}

// String implementa fmt.Stringer para mostrar el producto de forma legible en consola.
func (p Producto) String() string {
	return fmt.Sprintf("%s - %s [%s]: $%.2f (stock: %d)", p.codigo, p.nombre, p.categoria, p.precio, p.stock)
}

// Cliente representa al comprador registrado con datos encapsulados.
type Cliente struct {
	cedula string
	nombre string
	correo string
}

// NuevoCliente crea un Cliente validando formato de cédula, nombre y correo.
func NuevoCliente(cedula, nombre, correo string) (Cliente, error) {
	c := Cliente{
		cedula: strings.TrimSpace(cedula),
		nombre: strings.TrimSpace(nombre),
		correo: strings.TrimSpace(correo),
	}
	if err := c.Validar(); err != nil {
		return Cliente{}, NuevoErrorNegocio("modelo", "NuevoCliente", "registro de cliente rechazado", err)
	}
	return c, nil
}

// Validar aplica las reglas de validación de cédula ecuatoriana (10 dígitos) y correo.
func (c Cliente) Validar() error {
	if len(c.cedula) != 10 {
		return ErrCedulaInvalida
	}
	for _, ch := range c.cedula {
		if ch < '0' || ch > '9' {
			return ErrCedulaInvalida
		}
	}
	if c.nombre == "" {
		return ErrNombreInvalido
	}
	atIdx := strings.Index(c.correo, "@")
	dotIdx := strings.LastIndex(c.correo, ".")
	if atIdx <= 0 || dotIdx <= atIdx+1 || dotIdx >= len(c.correo)-1 {
		return ErrCorreoInvalido
	}
	return nil
}

// Cedula retorna el número de identificación del cliente.
func (c Cliente) Cedula() string { return c.cedula }

// Nombre retorna el nombre completo del cliente.
func (c Cliente) Nombre() string { return c.nombre }

// Correo retorna el correo electrónico del cliente.
func (c Cliente) Correo() string { return c.correo }

// String implementa fmt.Stringer para impresión limpia del cliente.
func (c Cliente) String() string {
	return fmt.Sprintf("%s (C.I. %s, %s)", c.nombre, c.cedula, c.correo)
}

// ItemCarrito encapsula un producto seleccionado y la cantidad solicitada.
type ItemCarrito struct {
	producto Producto
	cantidad int
}

// NuevoItemCarrito valida que la cantidad sea positiva antes de crear el ítem.
func NuevoItemCarrito(producto Producto, cantidad int) (ItemCarrito, error) {
	item := ItemCarrito{
		producto: producto,
		cantidad: cantidad,
	}
	if err := item.Validar(); err != nil {
		return ItemCarrito{}, NuevoErrorNegocio("modelo", "NuevoItemCarrito", producto.Codigo(), err)
	}
	return item, nil
}

// Validar comprueba que tanto el producto como la cantidad sean válidos.
func (i ItemCarrito) Validar() error {
	if err := i.producto.Validar(); err != nil {
		return err
	}
	if i.cantidad <= 0 {
		return ErrCantidadInvalida
	}
	return nil
}

// Producto retorna el producto asociado al ítem.
func (i ItemCarrito) Producto() Producto { return i.producto }

// Cantidad retorna la cantidad solicitada.
func (i ItemCarrito) Cantidad() int { return i.cantidad }

// Subtotal calcula el importe bruto (precio * cantidad) del ítem.
func (i ItemCarrito) Subtotal() float64 {
	return i.producto.Precio() * float64(i.cantidad)
}

// EstadoPedido define los estados posibles en el ciclo de vida de un pedido.
type EstadoPedido string

const (
	Pendiente EstadoPedido = "PENDIENTE"
	Pagado    EstadoPedido = "PAGADO"
	Cancelado EstadoPedido = "CANCELADO"
)

// Pedido representa una orden de compra con estado y montos encapsulados.
// El cambio de estado solo ocurre mediante MarcarPagado o Cancelar para evitar
// transiciones ilegales (por ejemplo, pagar dos veces o cancelar un pedido pagado).
type Pedido struct {
	numero         int
	cliente        Cliente
	items          []ItemCarrito
	subtotal       float64
	descuento      float64
	iva            float64
	total          float64
	estado         EstadoPedido
	metodoPago     string
	referenciaPago string
}

// NuevoPedido construye un Pedido en estado PENDIENTE realizando copia defensiva
// de los ítems para evitar que modificaciones externas alteren la orden ya emitida.
func NuevoPedido(
	numero int,
	cliente Cliente,
	items []ItemCarrito,
	subtotal, descuento, iva, total float64,
) (Pedido, error) {
	copiaItems := make([]ItemCarrito, len(items))
	copy(copiaItems, items)

	p := Pedido{
		numero:    numero,
		cliente:   cliente,
		items:     copiaItems,
		subtotal:  subtotal,
		descuento: descuento,
		iva:       iva,
		total:     total,
		estado:    Pendiente,
	}
	if err := p.Validar(); err != nil {
		return Pedido{}, NuevoErrorNegocio("modelo", "NuevoPedido", "no se pudo construir el pedido", err)
	}
	return p, nil
}

// Validar comprueba todas las invariantes de un Pedido.
func (p Pedido) Validar() error {
	if p.numero <= 0 {
		return ErrNumeroPedidoInvalido
	}
	if err := p.cliente.Validar(); err != nil {
		return err
	}
	if len(p.items) == 0 {
		return ErrCarritoVacio
	}
	for _, item := range p.items {
		if err := item.Validar(); err != nil {
			return err
		}
	}
	if p.total < 0 {
		return ErrTotalInvalido
	}
	return nil
}

// Numero retorna el identificador secuencial del pedido.
func (p Pedido) Numero() int { return p.numero }

// Cliente retorna el cliente titular del pedido.
func (p Pedido) Cliente() Cliente { return p.cliente }

// Items devuelve una copia defensiva del detalle de productos del pedido.
func (p Pedido) Items() []ItemCarrito {
	copia := make([]ItemCarrito, len(p.items))
	copy(copia, p.items)
	return copia
}

// Subtotal retorna el subtotal antes de descuentos e IVA.
func (p Pedido) Subtotal() float64 { return p.subtotal }

// Descuento retorna el valor descontado.
func (p Pedido) Descuento() float64 { return p.descuento }

// IVA retorna el impuesto calculado (15 % en Ecuador).
func (p Pedido) IVA() float64 { return p.iva }

// Total retorna el monto final a pagar.
func (p Pedido) Total() float64 { return p.total }

// Estado retorna el estado actual del pedido.
func (p Pedido) Estado() EstadoPedido { return p.estado }

// MetodoPago retorna el nombre del método usado al pagar (vacío si está pendiente).
func (p Pedido) MetodoPago() string { return p.metodoPago }

// ReferenciaPago retorna la referencia o comprobante enmascarado del pago.
func (p Pedido) ReferenciaPago() string { return p.referenciaPago }

// MarcarPagado realiza la transición controlada de PENDIENTE a PAGADO.
func (p *Pedido) MarcarPagado(metodo, referencia string) error {
	if p.estado == Pagado {
		return NuevoErrorNegocio("modelo", "MarcarPagado", fmt.Sprintf("pedido #%d", p.numero), ErrPedidoYaPagado)
	}
	if p.estado == Cancelado {
		return NuevoErrorNegocio("modelo", "MarcarPagado", fmt.Sprintf("pedido #%d", p.numero), ErrPedidoCancelado)
	}
	p.estado = Pagado
	p.metodoPago = strings.TrimSpace(metodo)
	p.referenciaPago = strings.TrimSpace(referencia)
	return nil
}

// Cancelar anula un pedido solo si aún se encuentra en estado PENDIENTE.
func (p *Pedido) Cancelar() error {
	if p.estado == Pagado {
		return NuevoErrorNegocio("modelo", "Cancelar", fmt.Sprintf("pedido #%d", p.numero), ErrPedidoYaPagado)
	}
	if p.estado == Cancelado {
		return NuevoErrorNegocio("modelo", "Cancelar", fmt.Sprintf("pedido #%d", p.numero), ErrPedidoCancelado)
	}
	p.estado = Cancelado
	return nil
}

// String implementa fmt.Stringer para presentar un resumen claro del pedido.
func (p Pedido) String() string {
	return fmt.Sprintf("Pedido #%d | %s | Items: %d | Total: $%.2f | Estado: %s",
		p.numero, p.cliente.Nombre(), len(p.items), p.total, p.estado)
}
