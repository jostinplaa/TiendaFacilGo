package catalogo

import (
	"testing"
	"tiendafacil/modelo"
)

func ejemplos() []modelo.Producto {
	return []modelo.Producto{
		{Codigo: "P01", Nombre: "Audífonos", Categoria: "Electrónica", Precio: 25, Stock: 10},
		{Codigo: "P02", Nombre: "Camiseta", Categoria: "Ropa", Precio: 15, Stock: 0},
		{Codigo: "P03", Nombre: "Gorra", Categoria: "Ropa", Precio: 8, Stock: 5},
	}
}

func TestFiltrar(t *testing.T) {
	if got := Filtrar(ejemplos(), HayStock); len(got) != 2 {
		t.Errorf("con stock debería haber 2, hay %d", len(got))
	}
	if got := Filtrar(ejemplos(), DeCategoria("Ropa")); len(got) != 2 {
		t.Errorf("categoría Ropa debería tener 2, tiene %d", len(got))
	}
}

func TestBuscarYOrdenar(t *testing.T) {
	if p, ok := Buscar(ejemplos(), "P03"); !ok || p.Nombre != "Gorra" {
		t.Errorf("Buscar P03 = %v %v", p, ok)
	}
	if _, ok := Buscar(ejemplos(), "P99"); ok {
		t.Error("P99 no existe")
	}
	original := ejemplos()
	ordenada := OrdenarPorPrecio(original)
	if ordenada[0].Nombre != "Gorra" || original[0].Nombre != "Audífonos" {
		t.Error("la ordenada empieza con Gorra y la original no debe cambiar")
	}
}
