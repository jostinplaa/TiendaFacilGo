// Paquete servicios: módulo 7 (Unidad 4), expone el sistema como servicios web.
//
// Cada servicio recibe y devuelve datos en formato JSON (serialización con
// encoding/json). La Tienda guarda el estado del sistema de forma
// ENCAPSULADA (campos privados) y protegida con un candado (sync.Mutex),
// porque el servidor web atiende varias peticiones al mismo tiempo.
package servicios

import (
	"fmt"
	"sync"
	"tiendafacil/carrito"
	"tiendafacil/catalogo"
	"tiendafacil/errores"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
	"tiendafacil/pedidos"
	"tiendafacil/usuarios"
)

// Tienda es el estado del sistema mientras el servidor está encendido.
// Todos sus campos son privados: solo se modifican con sus métodos.
type Tienda struct {
	mu         sync.Mutex
	inventario []modelo.Producto
	clientes   map[string]modelo.Cliente // clave: cédula
	pedidos    []modelo.Pedido
	siguiente  int // número del próximo pedido
}

// NuevaTienda crea la tienda con un inventario inicial de ejemplo.
func NuevaTienda() *Tienda {
	return &Tienda{
		inventario: []modelo.Producto{
			{Codigo: "P01", Nombre: "Audífonos Bluetooth", Categoria: "Electrónica", Precio: 25.00, Stock: 10},
			{Codigo: "P02", Nombre: "Mouse inalámbrico", Categoria: "Electrónica", Precio: 12.50, Stock: 3},
			{Codigo: "P03", Nombre: "Camiseta UIDE", Categoria: "Ropa", Precio: 15.00, Stock: 20},
			{Codigo: "P04", Nombre: "Termo de acero", Categoria: "Hogar", Precio: 9.90, Stock: 0},
		},
		clientes:  map[string]modelo.Cliente{},
		siguiente: 1,
	}
}

// Productos devuelve el catálogo, aplicando filtros opcionales con
// catalogo.Filtrar (programación funcional de la Unidad 1).
func (t *Tienda) Productos(categoria string, soloConStock bool) []modelo.Producto {
	t.mu.Lock()
	defer t.mu.Unlock()
	lista := t.inventario
	if categoria != "" {
		lista = catalogo.Filtrar(lista, catalogo.DeCategoria(categoria))
	}
	if soloConStock {
		lista = catalogo.Filtrar(lista, catalogo.HayStock)
	}
	return catalogo.OrdenarPorPrecio(lista)
}

// Producto busca un producto por código.
func (t *Tienda) Producto(codigo string) (modelo.Producto, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, ok := catalogo.Buscar(t.inventario, codigo)
	if !ok {
		return p, fmt.Errorf("producto %s: %w", codigo, errores.ErrProductoNoEncontrado)
	}
	return p, nil
}

// AgregarProducto valida y agrega un producto nuevo al inventario.
func (t *Tienda) AgregarProducto(p modelo.Producto) (modelo.Producto, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if p.Codigo == "" || p.Nombre == "" {
		return p, errores.ErrNombreVacio
	}
	if p.Precio <= 0 || p.Stock < 0 {
		return p, errores.ErrCantidadInvalida
	}
	if _, existe := catalogo.Buscar(t.inventario, p.Codigo); existe {
		return p, fmt.Errorf("el código %s ya existe", p.Codigo)
	}
	t.inventario = catalogo.Agregar(t.inventario, p) // devuelve una lista nueva
	return p, nil
}

// RegistrarCliente valida los datos con usuarios.Registrar y lo guarda.
func (t *Tienda) RegistrarCliente(cedula, nombre, correo string) (modelo.Cliente, error) {
	c, err := usuarios.Registrar(cedula, nombre, correo)
	if err != nil {
		return c, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clientes[c.Cedula()] = c
	return c, nil
}

// LineaPedido es lo que llega del cliente: código del producto y cantidad.
type LineaPedido struct {
	Codigo   string `json:"codigo"`
	Cantidad int    `json:"cantidad"`
}

// armarCarrito convierte las líneas en un carrito validado con carrito.Agregar.
// Debe llamarse con el candado ya tomado.
func (t *Tienda) armarCarrito(lineas []LineaPedido) ([]modelo.ItemCarrito, error) {
	items := []modelo.ItemCarrito{}
	for _, l := range lineas {
		p, ok := catalogo.Buscar(t.inventario, l.Codigo)
		if !ok {
			return nil, fmt.Errorf("producto %s: %w", l.Codigo, errores.ErrProductoNoEncontrado)
		}
		var err error
		items, err = carrito.Agregar(items, p, l.Cantidad)
		if err != nil {
			return nil, err
		}
	}
	return items, nil
}

// CotizarCarrito calcula subtotal y total (descuento + IVA 15 %) sin crear el pedido.
func (t *Tienda) CotizarCarrito(lineas []LineaPedido, descuento float64) (subtotal, total float64, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	items, err := t.armarCarrito(lineas)
	if err != nil {
		return 0, 0, err
	}
	return carrito.Subtotal(items), carrito.Total(items, carrito.Descuento(descuento)), nil
}

// CrearPedido arma el carrito y crea un pedido PENDIENTE para un cliente registrado.
func (t *Tienda) CrearPedido(cedula string, lineas []LineaPedido, descuento float64) (modelo.Pedido, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	cliente, ok := t.clientes[cedula]
	if !ok {
		return modelo.Pedido{}, fmt.Errorf("cliente %s no registrado", cedula)
	}
	items, err := t.armarCarrito(lineas)
	if err != nil {
		return modelo.Pedido{}, err
	}
	total := carrito.Total(items, carrito.Descuento(descuento))
	pedido, err := pedidos.Crear(t.siguiente, cliente, items, total)
	if err != nil {
		return pedido, err
	}
	t.pedidos = append(t.pedidos, pedido)
	t.siguiente++
	return pedido, nil
}

// PagarPedido cobra un pedido con el método elegido y descuenta el inventario.
// El método de pago llega como interfaz pagos.MetodoPago (polimorfismo).
func (t *Tienda) PagarPedido(numero int, metodo pagos.MetodoPago) (modelo.Pedido, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, p := range t.pedidos {
		if p.Numero() != numero {
			continue
		}
		pagado, inventarioNuevo, err := pedidos.Confirmar(t.inventario, p, metodo)
		if err != nil {
			return p, err
		}
		t.pedidos[i] = pagado
		t.inventario = inventarioNuevo
		return pagado, nil
	}
	return modelo.Pedido{}, fmt.Errorf("pedido %d no existe", numero)
}

// Pedidos devuelve una copia de la lista de pedidos.
func (t *Tienda) Pedidos() []modelo.Pedido {
	t.mu.Lock()
	defer t.mu.Unlock()
	copia := make([]modelo.Pedido, len(t.pedidos))
	copy(copia, t.pedidos)
	return copia
}

// Inventario devuelve una copia del inventario actual.
func (t *Tienda) Inventario() []modelo.Producto {
	t.mu.Lock()
	defer t.mu.Unlock()
	copia := make([]modelo.Producto, len(t.inventario))
	copy(copia, t.inventario)
	return copia
}
