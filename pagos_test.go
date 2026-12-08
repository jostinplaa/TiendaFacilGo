package pagos

import (
	"errors"
	"testing"
	"tiendafacil/errores"
	"tiendafacil/modelo"
)

func pedidoDePrueba(t *testing.T, total float64) modelo.Pedido {
	t.Helper()
	c, _ := modelo.NuevoCliente("1234567890", "Ana", "ana@correo.com")
	items := []modelo.ItemCarrito{{Producto: modelo.Producto{Codigo: "P01", Nombre: "Gorra", Precio: 8, Stock: 5}, Cantidad: 1}}
	p, err := modelo.NuevoPedido(1, c, items, total)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTarjeta(t *testing.T) {
	if _, err := NuevaTarjeta("1234", "Ana"); !errors.Is(err, errores.ErrTarjetaInvalida) {
		t.Errorf("tarjeta corta: llegó %v", err)
	}
	if _, err := NuevaTarjeta("1111 2222 3333 44ab", "Ana"); !errors.Is(err, errores.ErrTarjetaInvalida) {
		t.Errorf("tarjeta con letras: llegó %v", err)
	}
	tj, err := NuevaTarjeta("4111 1111 1111 1111", "Ana")
	if err != nil || tj.Enmascarada() != "**** **** **** 1111" {
		t.Errorf("tarjeta válida: %v %v", tj, err)
	}
}

func TestTransferenciaYEfectivo(t *testing.T) {
	if _, err := NuevaTransferencia("123"); !errors.Is(err, errores.ErrComprobanteInvalido) {
		t.Errorf("comprobante corto: llegó %v", err)
	}
	if _, err := NuevoEfectivo(0); !errors.Is(err, errores.ErrCantidadInvalida) {
		t.Errorf("efectivo 0: llegó %v", err)
	}
}

// Los tres métodos cumplen la interfaz MetodoPago.
func TestTodosCumplenLaInterfaz(t *testing.T) {
	tj, _ := NuevaTarjeta("4111111111111111", "Ana")
	tr, _ := NuevaTransferencia("COMP-123")
	ef, _ := NuevoEfectivo(100)
	for _, m := range []MetodoPago{tj, tr, ef} {
		if err := m.Validar(); err != nil {
			t.Errorf("%s debería validar: %v", m.Nombre(), err)
		}
	}
}

func TestPagarCambiaEstadoSinModificarOriginal(t *testing.T) {
	p := pedidoDePrueba(t, 10)
	tr, _ := NuevaTransferencia("COMP-123")
	pagado, err := Pagar(p, tr)
	if err != nil || pagado.Estado() != modelo.Pagado {
		t.Fatalf("el pago debería funcionar: %v", err)
	}
	if p.Estado() != modelo.Pendiente {
		t.Error("el pedido original debe seguir PENDIENTE")
	}
	if _, err := Pagar(pagado, tr); !errors.Is(err, errores.ErrPedidoNoPendiente) {
		t.Errorf("pagar dos veces: llegó %v", err)
	}
}

func TestEfectivoInsuficienteYMetodoNulo(t *testing.T) {
	p := pedidoDePrueba(t, 50)
	ef, _ := NuevoEfectivo(20)
	if _, err := Pagar(p, ef); !errors.Is(err, errores.ErrMontoInsuficiente) {
		t.Errorf("se esperaba ErrMontoInsuficiente, llegó %v", err)
	}
	if _, err := Pagar(p, nil); !errors.Is(err, errores.ErrMetodoPagoInvalido) {
		t.Errorf("método nulo: llegó %v", err)
	}
}
