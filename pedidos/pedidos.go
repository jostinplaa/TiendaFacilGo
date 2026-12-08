// Paquete pedidos: convierte el carrito en un pedido confirmado en estado
// PENDIENTE, valida stock de forma atómica y descuenta inventario sin mutar
// la lista original.
package pedidos

import (
	"fmt"
	"tiendafacil/carrito"
	"tiendafacil/catalogo"
	"tiendafacil/modelo"
)

// HayStockSuficiente valida que el inventario cubra todas las cantidades
// solicitadas en el carrito.
//
// Complejidad y diseño: primero agrupa las cantidades por código en un mapa
// (map[string]int) porque un carrito construido manualmente podría tener el mismo
// producto en más de una línea. Luego indexa el inventario por código para
// validar cada requerimiento en O(1) promedio sin modificar ningún dato.
func HayStockSuficiente(inventario []modelo.Producto, items []modelo.ItemCarrito) error {
	if len(items) == 0 {
		return modelo.NuevoErrorNegocio("pedidos", "HayStockSuficiente", "el carrito no tiene productos", modelo.ErrCarritoVacio)
	}

	requeridos := make(map[string]int, len(items))
	for _, item := range items {
		if err := item.Validar(); err != nil {
			return modelo.NuevoErrorNegocio("pedidos", "HayStockSuficiente", "ítem inválido en carrito", err)
		}
		codigo := item.Producto().Codigo()
		requeridos[codigo] += item.Cantidad()
	}

	stockActual := make(map[string]modelo.Producto, len(inventario))
	for _, prod := range inventario {
		stockActual[prod.Codigo()] = prod
	}

	for codigo, cantidadPedida := range requeridos {
		prod, existe := stockActual[codigo]
		if !existe {
			return modelo.NuevoErrorNegocio(
				"pedidos",
				"HayStockSuficiente",
				fmt.Sprintf("el producto %s no existe en inventario", codigo),
				modelo.ErrProductoNoEncontrado,
			)
		}
		if cantidadPedida > prod.Stock() {
			return modelo.NuevoErrorNegocio(
				"pedidos",
				"HayStockSuficiente",
				fmt.Sprintf("%s (%s): disponibles %d, solicitadas %d", prod.Codigo(), prod.Nombre(), prod.Stock(), cantidadPedida),
				modelo.ErrStockInsuficiente,
			)
		}
	}

	return nil
}

// Crear genera un nuevo Pedido en estado PENDIENTE tras validar cliente, carrito,
// disponibilidad de stock y estrategia de descuento.
func Crear(
	numero int,
	cliente modelo.Cliente,
	items []modelo.ItemCarrito,
	inventario []modelo.Producto,
	estrategia carrito.EstrategiaDescuento,
) (modelo.Pedido, error) {
	if numero <= 0 {
		return modelo.Pedido{}, modelo.NuevoErrorNegocio("pedidos", "Crear", "número de pedido", modelo.ErrNumeroPedidoInvalido)
	}
	if err := cliente.Validar(); err != nil {
		return modelo.Pedido{}, modelo.NuevoErrorNegocio("pedidos", "Crear", "cliente inválido", err)
	}
	if err := HayStockSuficiente(inventario, items); err != nil {
		return modelo.Pedido{}, err
	}
	if estrategia == nil {
		estrategia = carrito.SinDescuento{}
	}

	subtotal := carrito.Subtotal(items)
	baseImponible, err := estrategia.Aplicar(subtotal)
	if err != nil {
		return modelo.Pedido{}, modelo.NuevoErrorNegocio("pedidos", "Crear", estrategia.Nombre(), err)
	}
	descuento := subtotal - baseImponible
	iva := carrito.CalcularIVA(baseImponible)
	total := baseImponible + iva

	return modelo.NuevoPedido(numero, cliente, items, subtotal, descuento, iva, total)
}

// DescontarStock devuelve un inventario NUEVO con las unidades del pedido restadas.
//
// Garantía atómica (todo o nada): primero verifica que todos los productos existan
// y tengan stock suficiente en el inventario actual antes de construir el nuevo slice.
// De ese modo, si falla el último producto del pedido, nunca queda un descuento parcial.
func DescontarStock(inventario []modelo.Producto, pedido modelo.Pedido) ([]modelo.Producto, error) {
	items := pedido.Items()
	if err := HayStockSuficiente(inventario, items); err != nil {
		return nil, err
	}

	// Agrupamos el total vendido por código para descontar de una sola vez cada producto.
	vendidosPorCodigo := make(map[string]int, len(items))
	for _, item := range items {
		vendidosPorCodigo[item.Producto().Codigo()] += item.Cantidad()
	}

	nuevoInventario := make([]modelo.Producto, 0, len(inventario))
	for _, prod := range inventario {
		if cantVendida, ok := vendidosPorCodigo[prod.Codigo()]; ok {
			actualizado, err := prod.DescontarStock(cantVendida)
			if err != nil {
				return nil, err
			}
			nuevoInventario = append(nuevoInventario, actualizado)
		} else {
			nuevoInventario = append(nuevoInventario, prod)
		}
	}

	return nuevoInventario, nil
}

// GestorPedidos coordina el ciclo completo de emisión de pedidos y actualización
// de inventario trabajando contra la interfaz catalogo.RepositorioProductos.
type GestorPedidos struct {
	repo         catalogo.RepositorioProductos
	pedidos      []modelo.Pedido
	siguienteNum int
}

// NuevoGestorPedidos crea un gestor acoplado a cualquier implementación de RepositorioProductos.
func NuevoGestorPedidos(repo catalogo.RepositorioProductos) (*GestorPedidos, error) {
	if repo == nil {
		return nil, modelo.NuevoErrorNegocio("pedidos", "NuevoGestorPedidos", "repositorio nulo", modelo.ErrProductoNoEncontrado)
	}
	return &GestorPedidos{
		repo:         repo,
		pedidos:      []modelo.Pedido{},
		siguienteNum: 1,
	}, nil
}

// EmitirPedido crea el pedido desde un Carrito, descuenta el stock en el repositorio
// y registra el pedido en estado PENDIENTE para su posterior cobro.
func (g *GestorPedidos) EmitirPedido(
	cliente modelo.Cliente,
	c *carrito.Carrito,
	estrategia carrito.EstrategiaDescuento,
) (modelo.Pedido, error) {
	if c == nil || c.EstaVacio() {
		return modelo.Pedido{}, modelo.NuevoErrorNegocio("pedidos", "EmitirPedido", "carrito vacío o nulo", modelo.ErrCarritoVacio)
	}

	inventario := g.repo.Listar()
	pedido, err := Crear(g.siguienteNum, cliente, c.Items(), inventario, estrategia)
	if err != nil {
		return modelo.Pedido{}, err
	}

	nuevoInventario, err := DescontarStock(inventario, pedido)
	if err != nil {
		return modelo.Pedido{}, err
	}

	if err := g.repo.ReemplazarInventario(nuevoInventario); err != nil {
		return modelo.Pedido{}, err
	}

	g.pedidos = append(g.pedidos, pedido)
	g.siguienteNum++
	return pedido, nil
}

// ActualizarPedido guarda los cambios de estado (por ejemplo, tras pagar) buscando por número.
func (g *GestorPedidos) ActualizarPedido(actualizado modelo.Pedido) error {
	for idx, p := range g.pedidos {
		if p.Numero() == actualizado.Numero() {
			g.pedidos[idx] = actualizado
			return nil
		}
	}
	return modelo.NuevoErrorNegocio(
		"pedidos",
		"ActualizarPedido",
		fmt.Sprintf("pedido #%d no registrado", actualizado.Numero()),
		modelo.ErrNumeroPedidoInvalido,
	)
}

// Historial devuelve una copia defensiva de los pedidos registrados.
func (g *GestorPedidos) Historial() []modelo.Pedido {
	copia := make([]modelo.Pedido, len(g.pedidos))
	copy(copia, g.pedidos)
	return copia
}
