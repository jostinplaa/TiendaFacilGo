// Paquete catalogo: administra el inventario de productos de la tienda.
// Combina programación funcional (Filtrar, OrdenarPorPrecio, AgruparPorCategoria)
// con encapsulación e interfaces (RepositorioProductos y Catalogo).
package catalogo

import (
	"fmt"
	"sort"
	"tiendafacil/modelo"
)

// RepositorioProductos abstrae las operaciones sobre el catálogo para desacoplar
// los módulos de pedidos y reportes de la forma en que se almacenan los productos.
type RepositorioProductos interface {
	Agregar(p modelo.Producto) error
	Buscar(codigo string) (modelo.Producto, error)
	Listar() []modelo.Producto
	ReemplazarInventario(nuevos []modelo.Producto) error
}

// Catalogo encapsula la lista interna de productos y garantiza que no existan
// códigos duplicados ni productos inválidos.
type Catalogo struct {
	productos []modelo.Producto
}

// NuevoCatalogo crea un catálogo inicial validando cada producto y evitando duplicados.
func NuevoCatalogo(iniciales ...modelo.Producto) (*Catalogo, error) {
	c := &Catalogo{productos: []modelo.Producto{}}
	for _, p := range iniciales {
		if err := c.Agregar(p); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Agregar incorpora un nuevo producto si es válido y su código no está repetido.
func (c *Catalogo) Agregar(p modelo.Producto) error {
	if err := p.Validar(); err != nil {
		return modelo.NuevoErrorNegocio("catalogo", "Agregar", p.Codigo(), err)
	}
	for _, existente := range c.productos {
		if existente.Codigo() == p.Codigo() {
			return modelo.NuevoErrorNegocio("catalogo", "Agregar", fmt.Sprintf("código %s", p.Codigo()), modelo.ErrProductoDuplicado)
		}
	}
	c.productos = append(c.productos, p)
	return nil
}

// Buscar localiza un producto por código o retorna ErrProductoNoEncontrado envuelto.
func (c *Catalogo) Buscar(codigo string) (modelo.Producto, error) {
	return Buscar(c.productos, codigo)
}

// Listar retorna una copia defensiva del inventario para preservar la encapsulación.
func (c *Catalogo) Listar() []modelo.Producto {
	copia := make([]modelo.Producto, len(c.productos))
	copy(copia, c.productos)
	return copia
}

// ReemplazarInventario actualiza de forma atómica el catálogo completo tras
// validar que todos los productos entrantes sean íntegros y sin códigos duplicados.
func (c *Catalogo) ReemplazarInventario(nuevos []modelo.Producto) error {
	vistos := make(map[string]bool, len(nuevos))
	copia := make([]modelo.Producto, 0, len(nuevos))
	for _, p := range nuevos {
		if err := p.Validar(); err != nil {
			return modelo.NuevoErrorNegocio("catalogo", "ReemplazarInventario", p.Codigo(), err)
		}
		if vistos[p.Codigo()] {
			return modelo.NuevoErrorNegocio("catalogo", "ReemplazarInventario", p.Codigo(), modelo.ErrProductoDuplicado)
		}
		vistos[p.Codigo()] = true
		copia = append(copia, p)
	}
	c.productos = copia
	return nil
}

// Agregar devuelve una lista nueva con el producto agregado (estilo inmutable),
// validando previamente su integridad y evitando códigos duplicados.
func Agregar(productos []modelo.Producto, nuevo modelo.Producto) ([]modelo.Producto, error) {
	if err := nuevo.Validar(); err != nil {
		return nil, modelo.NuevoErrorNegocio("catalogo", "Agregar", nuevo.Codigo(), err)
	}
	resultado := make([]modelo.Producto, 0, len(productos)+1)
	for _, p := range productos {
		if p.Codigo() == nuevo.Codigo() {
			return nil, modelo.NuevoErrorNegocio("catalogo", "Agregar", nuevo.Codigo(), modelo.ErrProductoDuplicado)
		}
		resultado = append(resultado, p)
	}
	resultado = append(resultado, nuevo)
	return resultado, nil
}

// Buscar devuelve el producto con ese código o un error si no existe.
func Buscar(productos []modelo.Producto, codigo string) (modelo.Producto, error) {
	for _, p := range productos {
		if p.Codigo() == codigo {
			return p, nil
		}
	}
	return modelo.Producto{}, modelo.NuevoErrorNegocio(
		"catalogo",
		"Buscar",
		fmt.Sprintf("código %q", codigo),
		modelo.ErrProductoNoEncontrado,
	)
}

// Filtrar aplica una función de orden superior para seleccionar productos
// que cumplan cualquier predicado sin alterar el slice de entrada.
func Filtrar(productos []modelo.Producto, condicion func(modelo.Producto) bool) []modelo.Producto {
	resultado := []modelo.Producto{}
	if condicion == nil {
		return resultado
	}
	for _, p := range productos {
		if condicion(p) {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// HayStock es un predicado reutilizable para Filtrar: true si quedan unidades.
func HayStock(p modelo.Producto) bool {
	return p.Stock() > 0
}

// DeCategoria crea una clausura (closure) que recuerda la categoría buscada.
func DeCategoria(categoria string) func(modelo.Producto) bool {
	return func(p modelo.Producto) bool {
		return p.Categoria() == categoria
	}
}

// OrdenarPorPrecio devuelve una copia ordenada de menor a mayor precio.
func OrdenarPorPrecio(productos []modelo.Producto) []modelo.Producto {
	copia := make([]modelo.Producto, len(productos))
	copy(copia, productos)
	sort.Slice(copia, func(i, j int) bool {
		return copia[i].Precio() < copia[j].Precio()
	})
	return copia
}

// AgruparPorCategoria utiliza un mapa (O(1) amortizado por inserción) para
// organizar productos por su categoría comercial.
func AgruparPorCategoria(productos []modelo.Producto) map[string][]modelo.Producto {
	grupos := make(map[string][]modelo.Producto)
	for _, p := range productos {
		cat := p.Categoria()
		grupos[cat] = append(grupos[cat], p)
	}
	return grupos
}
