package pedidos

import (
	"errors"
	"testing"
	"tiendafacil/errores"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
)

func datos() ([]modelo.Producto, modelo.Cliente) {
	inv := []modelo.Producto{
		{Codigo: "P01", Nombre: "Audífonos", Precio: 25, Stock: 10},
		{Codigo: "P02", Nombre: "Mouse", Precio: 12.5, Stock: 3},
	}
	c, _ := modelo.NuevoCliente("1234567890", "Ana", "ana@correo.com")
	return inv, c
}

func TestCrearValida(t *testing.T) {
	inv, c := datos()
	if _, err := Crear(1, c, nil, 0); !errors.Is(err, errores.ErrCarritoVacio) {
		t.Errorf("carrito vacío: llegó %v", err)
	}
	demasiado := []modelo.ItemCarrito{{Producto: inv[1], Cantidad: 9}}
	_, err := Crear(1, c, demasiado, 10)
	var stock *errores.ErrStockInsuficiente
	if !errors.As(err, &stock) || stock.Disponible != 3 {
		t.Errorf("se esperaba *ErrStockInsuficiente, llegó %v", err)
	}
	if HayStockSuficiente(demasiado) {
		t.Error("HayStockSuficiente debe ser false")
	}
	ok := []modelo.ItemCarrito{{Producto: inv[1], Cantidad: 2}}
	p, err := Crear(1, c, ok, 28.75)
	if err != nil || p.Estado() != modelo.Pendiente || !HayStockSuficiente(ok) {
		t.Errorf("pedido válido: %v %v", p, err)
	}
}

func TestDescontarStockNoModificaElOriginal(t *testing.T) {
	inv, c := datos()
	p, _ := Crear(1, c, []modelo.ItemCarrito{{Producto: inv[0], Cantidad: 4}}, 100)
	nuevo, err := DescontarStock(inv, p)
	if err != nil {
		t.Fatal(err)
	}
	if nuevo[0].Stock != 6 || inv[0].Stock != 10 {
		t.Errorf("nuevo=%d original=%d; el original debe quedar en 10", nuevo[0].Stock, inv[0].Stock)
	}
}

func TestDescontarStockProductoInexistenteOSinStock(t *testing.T) {
	inv, c := datos()
	fantasma := modelo.Producto{Codigo: "P99", Nombre: "Fantasma", Stock: 5}
	p, _ := Crear(1, c, []modelo.ItemCarrito{{Producto: fantasma, Cantidad: 1}}, 1)
	if _, err := DescontarStock(inv, p); !errors.Is(err, errores.ErrProductoNoEncontrado) {
		t.Errorf("producto inexistente: llegó %v", err)
	}
	// el carrito cree que hay 10, pero el inventario real tiene solo 3
	viejo := modelo.Producto{Codigo: "P02", Nombre: "Mouse", Precio: 12.5, Stock: 10}
	p2, _ := Crear(2, c, []modelo.ItemCarrito{{Producto: viejo, Cantidad: 5}}, 10)
	if _, err := DescontarStock(inv, p2); err == nil {
		t.Error("debería fallar: el inventario real no alcanza")
	}
}

func TestConfirmarPagaYDescuenta(t *testing.T) {
	inv, c := datos()
	p, _ := Crear(1, c, []modelo.ItemCarrito{{Producto: inv[1], Cantidad: 2}}, 28.75)
	ef, _ := pagos.NuevoEfectivo(100)
	pagado, nuevoInv, err := Confirmar(inv, p, ef)
	if err != nil || pagado.Estado() != modelo.Pagado || nuevoInv[1].Stock != 1 {
		t.Fatalf("confirmar: %v %v %v", pagado, nuevoInv, err)
	}
}

func TestPagoFallidoNoDescuentaInventario(t *testing.T) {
	inv, c := datos()
	p, _ := Crear(1, c, []modelo.ItemCarrito{{Producto: inv[1], Cantidad: 2}}, 28.75)
	ef, _ := pagos.NuevoEfectivo(1) // no alcanza
	pedido, nuevoInv, err := Confirmar(inv, p, ef)
	if !errors.Is(err, errores.ErrMontoInsuficiente) {
		t.Fatalf("se esperaba ErrMontoInsuficiente, llegó %v", err)
	}
	if nuevoInv[1].Stock != 3 || pedido.Estado() != modelo.Pendiente {
		t.Error("si el pago falla, el inventario y el pedido no deben cambiar")
	}
}
