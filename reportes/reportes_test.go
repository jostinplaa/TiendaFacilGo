package reportes

import (
	"testing"
	"tiendafacil/modelo"
)

func TestReportesSoloCuentanPagados(t *testing.T) {
	c, _ := modelo.NuevoCliente("1234567890", "Ana", "ana@correo.com")
	gorra := modelo.Producto{Codigo: "P01", Nombre: "Gorra", Precio: 8, Stock: 5}
	items := []modelo.ItemCarrito{{Producto: gorra, Cantidad: 2}}
	p1, _ := modelo.NuevoPedido(1, c, items, 18.4)
	p2, _ := modelo.NuevoPedido(2, c, items, 18.4)
	p1, _ = p1.ConEstado(modelo.Pagado)

	todos := []modelo.Pedido{p1, p2}
	if got := TotalVendido(todos); got != 18.4 {
		t.Errorf("TotalVendido = %v, se esperaba 18.4 (solo el pagado)", got)
	}
	if got := UnidadesPorProducto(todos)["Gorra"]; got != 2 {
		t.Errorf("unidades de Gorra = %d, se esperaba 2", got)
	}
}

func TestStockBajo(t *testing.T) {
	inv := []modelo.Producto{{Codigo: "A", Stock: 2}, {Codigo: "B", Stock: 10}, {Codigo: "C", Stock: 3}}
	bajos := StockBajo(inv, 3)
	if len(bajos) != 1 || bajos[0].Codigo != "A" {
		t.Errorf("StockBajo(3) = %v, se esperaba solo A (menos de 3)", bajos)
	}
}
