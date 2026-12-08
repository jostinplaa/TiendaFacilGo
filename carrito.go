// Paquete carrito: módulo 3, arma la compra y calcula el total.
package carrito

import (
	"fmt"
	"tiendafacil/errores"
	"tiendafacil/modelo"
)

// IVA de Ecuador: 15 %.
const IVA = 0.15

// Agregar devuelve un carrito NUEVO con el producto agregado.
// El carrito anterior no se modifica. Si el producto ya estaba, suma las unidades.
// Devuelve error si la cantidad no es válida o si se pide más de lo que hay en stock.
func Agregar(carrito []modelo.ItemCarrito, p modelo.Producto, cantidad int) ([]modelo.ItemCarrito, error) {
	if cantidad <= 0 {
		return carrito, errores.ErrCantidadInvalida
	}
	nuevo := []modelo.ItemCarrito{}
	encontrado := false
	for _, item := range carrito {
		if item.Producto.Codigo == p.Codigo {
			// el producto ya estaba: se suman las unidades y se revisa el stock
			encontrado = true
			item.Cantidad = item.Cantidad + cantidad
			if item.Cantidad > p.Stock {
				return carrito, &errores.ErrStockInsuficiente{Producto: p.Nombre, Solicitado: item.Cantidad, Disponible: p.Stock}
			}
		}
		nuevo = append(nuevo, item)
	}
	if !encontrado {
		if cantidad > p.Stock {
			return carrito, &errores.ErrStockInsuficiente{Producto: p.Nombre, Solicitado: cantidad, Disponible: p.Stock}
		}
		nuevo = append(nuevo, modelo.ItemCarrito{Producto: p, Cantidad: cantidad})
	}
	return nuevo, nil
}

// Quitar devuelve un carrito nuevo sin el producto de ese código.
// Devuelve error si el producto no estaba en el carrito.
func Quitar(carrito []modelo.ItemCarrito, codigo string) ([]modelo.ItemCarrito, error) {
	nuevo := []modelo.ItemCarrito{}
	encontrado := false
	for _, item := range carrito {
		if item.Producto.Codigo == codigo {
			encontrado = true
		} else {
			nuevo = append(nuevo, item)
		}
	}
	if !encontrado {
		return carrito, fmt.Errorf("quitar %s: %w", codigo, errores.ErrProductoNoEncontrado)
	}
	return nuevo, nil
}

// Subtotal suma precio x cantidad de cada producto.
func Subtotal(carrito []modelo.ItemCarrito) float64 {
	suma := 0.0
	for _, item := range carrito {
		suma = suma + item.Producto.Precio*float64(item.Cantidad)
	}
	return suma
}

// Descuento crea y devuelve una función que quita un porcentaje.
// Ejemplo: Descuento(10) devuelve una función que quita el 10 %.
// El porcentaje se limita entre 0 y 100 para evitar descuentos absurdos.
func Descuento(porcentaje float64) func(float64) float64 {
	if porcentaje < 0 {
		porcentaje = 0
	}
	if porcentaje > 100 {
		porcentaje = 100
	}
	return func(valor float64) float64 {
		return valor - valor*porcentaje/100
	}
}

// SinDescuento es un "descuento" que no cambia el valor.
func SinDescuento(valor float64) float64 {
	return valor
}

// AplicarIVA suma el 15 % de IVA a un valor.
func AplicarIVA(valor float64) float64 {
	return valor + valor*IVA
}

// Total aplica primero el descuento y después el IVA.
// El descuento llega como función, así se puede usar cualquier descuento.
func Total(carrito []modelo.ItemCarrito, descuento func(float64) float64) float64 {
	subtotal := Subtotal(carrito)
	conDescuento := descuento(subtotal)
	return AplicarIVA(conDescuento)
}
