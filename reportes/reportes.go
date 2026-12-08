// Paquete reportes: módulo 6, información para que el dueño tome decisiones.
// Solo cuentan los pedidos que ya están PAGADOS.
package reportes

import (
	"tiendafacil/catalogo"
	"tiendafacil/modelo"
)

// TotalVendido suma el total de los pedidos que ya están PAGADOS.
func TotalVendido(pedidos []modelo.Pedido) float64 {
	suma := 0.0
	for _, pedido := range pedidos {
		if pedido.Estado() == modelo.Pagado {
			suma = suma + pedido.Total()
		}
	}
	return suma
}

// UnidadesPorProducto cuenta cuántas unidades se vendieron de cada producto
// (por nombre), solo de los pedidos PAGADOS.
func UnidadesPorProducto(pedidos []modelo.Pedido) map[string]int {
	unidades := map[string]int{}
	for _, pedido := range pedidos {
		if pedido.Estado() != modelo.Pagado {
			continue
		}
		for _, item := range pedido.Items() {
			unidades[item.Producto.Nombre] = unidades[item.Producto.Nombre] + item.Cantidad
		}
	}
	return unidades
}

// StockBajo devuelve los productos con menos stock que el mínimo.
// Reutiliza catalogo.Filtrar pasándole una función anónima que "recuerda"
// el mínimo (clausura).
func StockBajo(inventario []modelo.Producto, minimo int) []modelo.Producto {
	return catalogo.Filtrar(inventario, func(p modelo.Producto) bool {
		return p.Stock < minimo
	})
}
