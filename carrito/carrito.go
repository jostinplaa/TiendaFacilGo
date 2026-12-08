// Paquete carrito: gestiona la selección de productos, estrategias de descuento
// mediante interfaces y cálculo del IVA vigente en Ecuador (15 %).
package carrito

import (
	"fmt"
	"tiendafacil/modelo"
)

// IVA de Ecuador: 15 %.
const IVA = 0.15

// EstrategiaDescuento define una interfaz polimórfica para aplicar distintos
// tipos de promociones sobre el subtotal sin acoplar el carrito a una fórmula fija.
type EstrategiaDescuento interface {
	Nombre() string
	Aplicar(subtotal float64) (float64, error)
}

// SinDescuento implementa EstrategiaDescuento dejando el subtotal intacto.
type SinDescuento struct{}

// Nombre identifica la estrategia sin descuento.
func (SinDescuento) Nombre() string { return "Sin descuento (0%)" }

// Aplicar retorna el mismo subtotal recibido cuando es válido.
func (SinDescuento) Aplicar(subtotal float64) (float64, error) {
	if subtotal < 0 {
		return 0, modelo.ErrMontoInvalido
	}
	return subtotal, nil
}

// DescuentoPorcentaje encapsula un porcentaje validado entre 0 y 100.
type DescuentoPorcentaje struct {
	porcentaje float64
}

// NuevoDescuentoPorcentaje construye una estrategia validando el rango del descuento.
func NuevoDescuentoPorcentaje(porcentaje float64) (DescuentoPorcentaje, error) {
	if porcentaje < 0 || porcentaje > 100 {
		return DescuentoPorcentaje{}, modelo.NuevoErrorNegocio(
			"carrito",
			"NuevoDescuentoPorcentaje",
			fmt.Sprintf("porcentaje %.2f fuera de rango", porcentaje),
			modelo.ErrDescuentoInvalido,
		)
	}
	return DescuentoPorcentaje{porcentaje: porcentaje}, nil
}

// Nombre describe el porcentaje aplicado.
func (d DescuentoPorcentaje) Nombre() string {
	return fmt.Sprintf("Descuento %.0f%%", d.porcentaje)
}

// Porcentaje expone de solo lectura el porcentaje encapsulado.
func (d DescuentoPorcentaje) Porcentaje() float64 {
	return d.porcentaje
}

// Aplicar calcula el monto luego de restar el porcentaje configurado.
func (d DescuentoPorcentaje) Aplicar(subtotal float64) (float64, error) {
	if subtotal < 0 {
		return 0, modelo.ErrMontoInvalido
	}
	return subtotal - subtotal*d.porcentaje/100, nil
}

// DescuentoFuncion adapta funciones puras del Autónomo 1 a la interfaz EstrategiaDescuento.
type DescuentoFuncion struct {
	Etiqueta string
	Fn       func(float64) float64
}

// Nombre retorna la etiqueta descriptiva de la función de descuento.
func (d DescuentoFuncion) Nombre() string {
	if d.Etiqueta == "" {
		return "Descuento personalizado"
	}
	return d.Etiqueta
}

// Aplicar ejecuta la función encapsulada validando que el resultado no sea negativo.
func (d DescuentoFuncion) Aplicar(subtotal float64) (float64, error) {
	if d.Fn == nil || subtotal < 0 {
		return 0, modelo.ErrMontoInvalido
	}
	resultado := d.Fn(subtotal)
	if resultado < 0 {
		return 0, modelo.ErrDescuentoInvalido
	}
	return resultado, nil
}

// ResumenCompra agrupa el desglose financiero calculado para un carrito.
type ResumenCompra struct {
	Subtotal     float64
	Descuento    float64
	BaseImponible float64
	IVA          float64
	Total        float64
}

// Carrito encapsula los ítems seleccionados por el cliente y evita cantidades
// inválidas o superiores al stock disponible del producto en ese momento.
type Carrito struct {
	items []modelo.ItemCarrito
}

// NuevoCarrito crea un carrito vacío listo para operar.
func NuevoCarrito() *Carrito {
	return &Carrito{items: []modelo.ItemCarrito{}}
}

// Agregar valida la cantidad y el stock disponible; si el producto ya está en
// el carrito, acumula la cantidad validando el total combinado contra el stock.
func (c *Carrito) Agregar(p modelo.Producto, cantidad int) error {
	if err := p.Validar(); err != nil {
		return modelo.NuevoErrorNegocio("carrito", "Agregar", p.Codigo(), err)
	}
	if cantidad <= 0 {
		return modelo.NuevoErrorNegocio("carrito", "Agregar", p.Codigo(), modelo.ErrCantidadInvalida)
	}

	// Si el producto ya existía en el carrito, verificamos la suma acumulada
	// para no permitir evadir el límite de stock agregando en múltiples pasos.
	for idx, item := range c.items {
		if item.Producto().Codigo() == p.Codigo() {
			nuevaCantidad := item.Cantidad() + cantidad
			if nuevaCantidad > p.Stock() {
				return modelo.NuevoErrorNegocio(
					"carrito",
					"Agregar",
					fmt.Sprintf("%s: en carrito %d + %d supera stock %d", p.Codigo(), item.Cantidad(), cantidad, p.Stock()),
					modelo.ErrStockInsuficiente,
				)
			}
			actualizado, err := modelo.NuevoItemCarrito(p, nuevaCantidad)
			if err != nil {
				return err
			}
			c.items[idx] = actualizado
			return nil
		}
	}

	if cantidad > p.Stock() {
		return modelo.NuevoErrorNegocio(
			"carrito",
			"Agregar",
			fmt.Sprintf("%s: solicitadas %d, disponibles %d", p.Codigo(), cantidad, p.Stock()),
			modelo.ErrStockInsuficiente,
		)
	}
	nuevoItem, err := modelo.NuevoItemCarrito(p, cantidad)
	if err != nil {
		return err
	}
	c.items = append(c.items, nuevoItem)
	return nil
}

// Quitar elimina un producto del carrito por su código o retorna error si no existe.
func (c *Carrito) Quitar(codigo string) error {
	nuevaLista := make([]modelo.ItemCarrito, 0, len(c.items))
	encontrado := false
	for _, item := range c.items {
		if item.Producto().Codigo() == codigo {
			encontrado = true
			continue
		}
		nuevaLista = append(nuevaLista, item)
	}
	if !encontrado {
		return modelo.NuevoErrorNegocio("carrito", "Quitar", fmt.Sprintf("código %q no está en el carrito", codigo), modelo.ErrProductoNoEncontrado)
	}
	c.items = nuevaLista
	return nil
}

// Items devuelve una copia defensiva de los ítems para proteger la encapsulación.
func (c *Carrito) Items() []modelo.ItemCarrito {
	copia := make([]modelo.ItemCarrito, len(c.items))
	copy(copia, c.items)
	return copia
}

// EstaVacio indica si el carrito aún no tiene productos.
func (c *Carrito) EstaVacio() bool {
	return len(c.items) == 0
}

// Subtotal calcula la suma de precio x cantidad de los ítems del carrito.
func (c *Carrito) Subtotal() float64 {
	return Subtotal(c.items)
}

// CalcularResumen aplica la estrategia de descuento recibida por interfaz y el IVA del 15 %.
func (c *Carrito) CalcularResumen(estrategia EstrategiaDescuento) (ResumenCompra, error) {
	if c.EstaVacio() {
		return ResumenCompra{}, modelo.NuevoErrorNegocio("carrito", "CalcularResumen", "carrito vacío", modelo.ErrCarritoVacio)
	}
	if estrategia == nil {
		estrategia = SinDescuento{}
	}
	subtotal := c.Subtotal()
	conDescuento, err := estrategia.Aplicar(subtotal)
	if err != nil {
		return ResumenCompra{}, modelo.NuevoErrorNegocio("carrito", "CalcularResumen", estrategia.Nombre(), err)
	}
	montoDescuento := subtotal - conDescuento
	iva := CalcularIVA(conDescuento)
	total := conDescuento + iva
	return ResumenCompra{
		Subtotal:      subtotal,
		Descuento:     montoDescuento,
		BaseImponible: conDescuento,
		IVA:           iva,
		Total:         total,
	}, nil
}

// Agregar devuelve un slice nuevo con el producto agregado (función pura del Autónomo 1).
func Agregar(carrito []modelo.ItemCarrito, p modelo.Producto, cantidad int) ([]modelo.ItemCarrito, error) {
	if cantidad <= 0 {
		return nil, modelo.NuevoErrorNegocio("carrito", "Agregar", p.Codigo(), modelo.ErrCantidadInvalida)
	}
	if cantidad > p.Stock() {
		return nil, modelo.NuevoErrorNegocio("carrito", "Agregar", p.Codigo(), modelo.ErrStockInsuficiente)
	}
	item, err := modelo.NuevoItemCarrito(p, cantidad)
	if err != nil {
		return nil, err
	}
	nuevo := make([]modelo.ItemCarrito, len(carrito), len(carrito)+1)
	copy(nuevo, carrito)
	nuevo = append(nuevo, item)
	return nuevo, nil
}

// Quitar devuelve un slice nuevo sin el producto indicado.
func Quitar(carrito []modelo.ItemCarrito, codigo string) []modelo.ItemCarrito {
	nuevo := []modelo.ItemCarrito{}
	for _, item := range carrito {
		if item.Producto().Codigo() != codigo {
			nuevo = append(nuevo, item)
		}
	}
	return nuevo
}

// Subtotal suma precio x cantidad de cada ítem del carrito.
func Subtotal(carrito []modelo.ItemCarrito) float64 {
	suma := 0.0
	for _, item := range carrito {
		suma += item.Subtotal()
	}
	return suma
}

// Descuento crea una clausura (closure) que aplica un porcentaje de descuento.
func Descuento(porcentaje float64) func(float64) float64 {
	return func(valor float64) float64 {
		return valor - valor*porcentaje/100
	}
}

// CalcularIVA calcula únicamente el 15 % de IVA sobre una base imponible.
func CalcularIVA(valor float64) float64 {
	return valor * IVA
}

// AplicarIVA suma el 15 % de IVA a un valor.
func AplicarIVA(valor float64) float64 {
	return valor + CalcularIVA(valor)
}

// Total compone descuento e IVA en una sola llamada funcional.
func Total(carrito []modelo.ItemCarrito, descuento func(float64) float64) float64 {
	subtotal := Subtotal(carrito)
	conDescuento := descuento(subtotal)
	return AplicarIVA(conDescuento)
}
