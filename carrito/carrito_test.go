package carrito

import (
	"errors"
	"math"
	"testing"
	"tiendafacil/errores"
	"tiendafacil/modelo"
)

var audifonos = modelo.Producto{Codigo: "P01", Nombre: "Audífonos", Precio: 25, Stock: 10}
var camiseta = modelo.Producto{Codigo: "P03", Nombre: "Camiseta", Precio: 15, Stock: 20}
var mouse = modelo.Producto{Codigo: "P02", Nombre: "Mouse", Precio: 12.5, Stock: 3}

func TestTotalConDescuentoEIVA(t *testing.T) {
	c, _ := Agregar(nil, audifonos, 1)
	c, _ = Agregar(c, camiseta, 2)
	if got := Subtotal(c); got != 55 {
		t.Errorf("Subtotal = %v, se esperaba 55", got)
	}
	// 55 con 10 % de descuento = 49.5; con IVA 15 % = 56.925
	if got := Total(c, Descuento(10)); math.Abs(got-56.925) > 1e-9 {
		t.Errorf("Total = %v, se esperaba 56.925", got)
	}
}

func TestAgregarNoModificaElOriginal(t *testing.T) {
	original := []modelo.ItemCarrito{}
	nuevo, err := Agregar(original, audifonos, 2)
	if err != nil || len(original) != 0 || len(nuevo) != 1 {
		t.Errorf("original=%d nuevo=%d err=%v", len(original), len(nuevo), err)
	}
}

func TestAgregarSumaUnidadesYValidaStock(t *testing.T) {
	c, _ := Agregar(nil, mouse, 2)
	c, err := Agregar(c, mouse, 1)
	if err != nil || len(c) != 1 || c[0].Cantidad != 3 {
		t.Fatalf("debería sumar a 3 unidades en una sola línea: %v %v", c, err)
	}
	_, err = Agregar(c, mouse, 1)
	var stock *errores.ErrStockInsuficiente
	if !errors.As(err, &stock) || stock.Solicitado != 4 || stock.Disponible != 3 {
		t.Errorf("se esperaba *ErrStockInsuficiente (pidió 4, hay 3), llegó %v", err)
	}
}

func TestAgregarCantidadInvalidaYQuitar(t *testing.T) {
	if _, err := Agregar(nil, mouse, 0); !errors.Is(err, errores.ErrCantidadInvalida) {
		t.Errorf("cantidad 0: llegó %v", err)
	}
	c, _ := Agregar(nil, mouse, 1)
	if _, err := Quitar(c, "P99"); !errors.Is(err, errores.ErrProductoNoEncontrado) {
		t.Errorf("quitar inexistente: llegó %v", err)
	}
	vacio, err := Quitar(c, "P02")
	if err != nil || len(vacio) != 0 {
		t.Errorf("quitar existente: %v %v", vacio, err)
	}
}

func TestDescuentoLimitaElPorcentaje(t *testing.T) {
	if got := Descuento(150)(100); got != 0 {
		t.Errorf("150 %% debe limitarse a 100 %%, valor = %v", got)
	}
	if got := Descuento(-10)(100); got != 100 {
		t.Errorf("descuento negativo debe ser 0 %%, valor = %v", got)
	}
}
