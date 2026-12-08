// Paquete pedidos: módulo 4, convierte el carrito en pedido y controla el stock.
package pedidos

import (
	"fmt"
	"tiendafacil/errores"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
)

// VerificarStock revisa cada producto del carrito y devuelve un error
// *ErrStockInsuficiente en el primero que no tenga unidades suficientes.
// Devuelve nil si todo está bien.
func VerificarStock(carrito []modelo.ItemCarrito) error {
	for _, item := range carrito {
		if item.Cantidad > item.Producto.Stock {
			return &errores.ErrStockInsuficiente{
				Producto:   item.Producto.Nombre,
				Solicitado: item.Cantidad,
				Disponible: item.Producto.Stock,
			}
		}
	}
	return nil
}

// HayStockSuficiente es la versión sencilla: solo dice true o false.
func HayStockSuficiente(carrito []modelo.ItemCarrito) bool {
	return VerificarStock(carrito) == nil
}

// Crear arma el pedido en estado PENDIENTE, pero solo si el carrito no está
// vacío y hay stock. Devuelve un error que explica por qué no se pudo.
func Crear(numero int, cliente modelo.Cliente, carrito []modelo.ItemCarrito, total float64) (modelo.Pedido, error) {
	if len(carrito) == 0 {
		return modelo.Pedido{}, errores.ErrCarritoVacio
	}
	if err := VerificarStock(carrito); err != nil {
		return modelo.Pedido{}, fmt.Errorf("crear pedido %d: %w", numero, err)
	}
	return modelo.NuevoPedido(numero, cliente, carrito, total)
}

// DescontarStock devuelve un inventario NUEVO con las unidades vendidas
// restadas. El inventario original no se modifica.
//
// Es "todo o nada": si cualquier producto del pedido no existe o no tiene
// stock suficiente, se devuelve el inventario original sin cambios y un
// error; nunca queda un inventario a medias.
func DescontarStock(inventario []modelo.Producto, pedido modelo.Pedido) ([]modelo.Producto, error) {
	nuevo := make([]modelo.Producto, len(inventario))
	copy(nuevo, inventario) // trabajamos sobre una copia

	for _, item := range pedido.Items() {
		encontrado := false
		for i := range nuevo {
			if nuevo[i].Codigo != item.Producto.Codigo {
				continue
			}
			encontrado = true
			if item.Cantidad > nuevo[i].Stock {
				return inventario, &errores.ErrStockInsuficiente{
					Producto:   nuevo[i].Nombre,
					Solicitado: item.Cantidad,
					Disponible: nuevo[i].Stock,
				}
			}
			nuevo[i].Stock = nuevo[i].Stock - item.Cantidad
		}
		if !encontrado {
			return inventario, fmt.Errorf("descontar %s: %w", item.Producto.Codigo, errores.ErrProductoNoEncontrado)
		}
	}
	return nuevo, nil
}

// Confirmar cobra el pedido y descuenta el inventario, en este orden:
//  1. Calcula el inventario nuevo (si no hay stock, falla aquí y NO se cobra nada).
//  2. Cobra con el método de pago (si el pago falla, el inventario no cambia).
//  3. Devuelve el pedido PAGADO y el inventario nuevo.
//
// Como DescontarStock no modifica nada, el inventario solo cambia si el
// pedido se pagó bien. Así nunca se cobra sin stock ni se descuenta sin cobrar.
func Confirmar(inventario []modelo.Producto, pedido modelo.Pedido, metodo pagos.MetodoPago) (modelo.Pedido, []modelo.Producto, error) {
	inventarioNuevo, err := DescontarStock(inventario, pedido)
	if err != nil {
		return pedido, inventario, fmt.Errorf("confirmar pedido %d: %w", pedido.Numero(), err)
	}
	pagado, err := pagos.Pagar(pedido, metodo)
	if err != nil {
		return pedido, inventario, err
	}
	return pagado, inventarioNuevo, nil
}
