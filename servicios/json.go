package servicios

import (
	"tiendafacil/modelo"
)

// Como Cliente y Pedido tienen campos privados (encapsulación), encoding/json
// no puede leerlos directamente. Por eso se convierten a estas estructuras
// públicas (DTO) con etiquetas json, solo para enviarlas por la red.

// ClienteJSON es la forma en que un cliente viaja en JSON (cédula oculta).
type ClienteJSON struct {
	Nombre string `json:"nombre"`
	Cedula string `json:"cedula"`
	Correo string `json:"correo"`
}

// ProductoJSON es la forma en que un producto viaja en JSON.
type ProductoJSON struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

// ItemJSON es una línea del pedido.
type ItemJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Cantidad int     `json:"cantidad"`
	Precio   float64 `json:"precio"`
}

// PedidoJSON es la forma en que un pedido viaja en JSON.
type PedidoJSON struct {
	Numero  int         `json:"numero"`
	Cliente ClienteJSON `json:"cliente"`
	Items   []ItemJSON  `json:"items"`
	Total   float64     `json:"total"`
	Estado  string      `json:"estado"`
}

func aProductoJSON(p modelo.Producto) ProductoJSON {
	return ProductoJSON{Codigo: p.Codigo, Nombre: p.Nombre, Categoria: p.Categoria, Precio: p.Precio, Stock: p.Stock}
}

func aProductosJSON(lista []modelo.Producto) []ProductoJSON {
	r := []ProductoJSON{}
	for _, p := range lista {
		r = append(r, aProductoJSON(p))
	}
	return r
}

func aClienteJSON(c modelo.Cliente) ClienteJSON {
	return ClienteJSON{Nombre: c.Nombre(), Cedula: c.CedulaOculta(), Correo: c.Correo()}
}

func aPedidoJSON(p modelo.Pedido) PedidoJSON {
	items := []ItemJSON{}
	for _, it := range p.Items() {
		items = append(items, ItemJSON{Codigo: it.Producto.Codigo, Nombre: it.Producto.Nombre, Cantidad: it.Cantidad, Precio: it.Producto.Precio})
	}
	return PedidoJSON{Numero: p.Numero(), Cliente: aClienteJSON(p.Cliente()), Items: items, Total: redondear(p.Total()), Estado: string(p.Estado())}
}

// redondear deja el valor con 2 decimales para mostrar dinero.
func redondear(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

func aProducto(p ProductoJSON) modelo.Producto {
	return modelo.Producto{Codigo: p.Codigo, Nombre: p.Nombre, Categoria: p.Categoria, Precio: p.Precio, Stock: p.Stock}
}
