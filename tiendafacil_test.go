package main

import (
	"errors"
	"testing"
	"tiendafacil/carrito"
	"tiendafacil/catalogo"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
	"tiendafacil/pedidos"
	"tiendafacil/reportes"
	"tiendafacil/usuarios"
)

func TestEncapsulacionYValidacionModelo(t *testing.T) {
	if _, err := modelo.NuevoProducto("", "Test", "Cat", 10, 1); !errors.Is(err, modelo.ErrCodigoInvalido) {
		t.Fatalf("se esperaba ErrCodigoInvalido, se obtuvo: %v", err)
	}
	if _, err := modelo.NuevoProducto("P1", "Test", "Cat", -1, 1); !errors.Is(err, modelo.ErrPrecioInvalido) {
		t.Fatalf("se esperaba ErrPrecioInvalido, se obtuvo: %v", err)
	}
	if _, err := modelo.NuevoCliente("123", "Ana", "ana@mail.com"); !errors.Is(err, modelo.ErrCedulaInvalida) {
		t.Fatalf("se esperaba ErrCedulaInvalida, se obtuvo: %v", err)
	}
	if _, err := usuarios.Registrar("2200000001", "Jostin", "correo_invalido"); !errors.Is(err, modelo.ErrCorreoInvalido) {
		t.Fatalf("se esperaba ErrCorreoInvalido, se obtuvo: %v", err)
	}
}

func TestFlujoPedidoPagoYReportes(t *testing.T) {
	p1, err := modelo.NuevoProducto("P01", "Audífonos", "Electrónica", 25.00, 10)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := modelo.NuevoProducto("P02", "Camiseta", "Ropa", 15.00, 2)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalogo.NuevoCatalogo(p1, p2)
	if err != nil {
		t.Fatal(err)
	}

	cliente, err := usuarios.Registrar("2200000001", "Jostin Herrera", "jostin@ejemplo.com")
	if err != nil {
		t.Fatal(err)
	}

	cart := carrito.NuevoCarrito()
	if err := cart.Agregar(p1, 1); err != nil {
		t.Fatal(err)
	}
	if err := cart.Agregar(p2, 2); err != nil {
		t.Fatal(err)
	}
	// Agregar 1 más debe fallar por stock insuficiente (2 en carrito + 1 > 2)
	if err := cart.Agregar(p2, 1); !errors.Is(err, modelo.ErrStockInsuficiente) {
		t.Fatalf("se esperaba ErrStockInsuficiente al superar stock, se obtuvo: %v", err)
	}

	desc, err := carrito.NuevoDescuentoPorcentaje(10)
	if err != nil {
		t.Fatal(err)
	}

	gestor, err := pedidos.NuevoGestorPedidos(cat)
	if err != nil {
		t.Fatal(err)
	}

	pedido, err := gestor.EmitirPedido(cliente, cart, desc)
	if err != nil {
		t.Fatal(err)
	}
	// Subtotal: 25 + 30 = 55; -10% = 49.50; +15% IVA = 56.925
	if pedido.Total() < 56.92 || pedido.Total() > 56.93 {
		t.Fatalf("total inesperado: %.4f", pedido.Total())
	}
	if pedido.Estado() != modelo.Pendiente {
		t.Fatalf("el pedido nuevo debe iniciar PENDIENTE, tiene: %s", pedido.Estado())
	}

	// Stock debe haberse descontado en el catálogo
	p2Actual, err := cat.Buscar("P02")
	if err != nil || p2Actual.Stock() != 0 {
		t.Fatalf("stock de P02 debía quedar en 0, quedó en %d (err=%v)", p2Actual.Stock(), err)
	}

	// Pago inválido con tarjeta corta
	proc := pagos.NuevoProcesadorPagos()
	if _, err := proc.Pagar(&pedido, "TARJETA", "1234"); !errors.Is(err, modelo.ErrDatoPagoInvalido) {
		t.Fatalf("se esperaba ErrDatoPagoInvalido, se obtuvo: %v", err)
	}

	// Pago válido con tarjeta enmascarada
	comp, err := proc.Pagar(&pedido, "TARJETA", "4532 1234 5678 9012")
	if err != nil {
		t.Fatal(err)
	}
	if comp.Referencia() != "**** **** **** 9012" {
		t.Fatalf("referencia esperada enmascarada, se obtuvo: %s", comp.Referencia())
	}
	if err := gestor.ActualizarPedido(pedido); err != nil {
		t.Fatal(err)
	}

	// Doble pago debe fallar
	if _, err := proc.Pagar(&pedido, "EFECTIVO", "EXACTO"); !errors.Is(err, modelo.ErrPedidoYaPagado) {
		t.Fatalf("se esperaba ErrPedidoYaPagado, se obtuvo: %v", err)
	}

	// Reportes
	historial := gestor.Historial()
	if vendido := reportes.TotalVendido(historial); vendido < 56.92 || vendido > 56.93 {
		t.Fatalf("total vendido inesperado: %.4f", vendido)
	}
	unidades := reportes.UnidadesPorProducto(historial)
	if unidades["P01"] != 1 || unidades["P02"] != 2 {
		t.Fatalf("conteo de unidades inesperado: %+v", unidades)
	}
	bajos, err := reportes.StockBajo(cat.Listar(), 0)
	if err != nil || len(bajos) != 1 || bajos[0].Codigo() != "P02" {
		t.Fatalf("se esperaba solo P02 en stock bajo <=0, se obtuvo: %+v (err=%v)", bajos, err)
	}
}
