package modelo

import (
	"errors"
	"testing"
	"tiendafacil/errores"
)

func TestNuevoCliente(t *testing.T) {
	casos := []struct {
		nombre, cedula, correo string
		esperado               error
	}{
		{"Ana", "1234567890", "ana@correo.com", nil},
		{"", "1234567890", "ana@correo.com", errores.ErrNombreVacio},
		{"Ana", "123", "ana@correo.com", errores.ErrCedulaInvalida},
		{"Ana", "12345678ab", "ana@correo.com", errores.ErrCedulaInvalida},
		{"Ana", "1234567890", "ana-correo.com", errores.ErrCorreoInvalido},
		{"Ana", "1234567890", "ana@correo", errores.ErrCorreoInvalido},
		{"Ana", "1234567890", "ana @correo.com", errores.ErrCorreoInvalido},
	}
	for _, c := range casos {
		_, err := NuevoCliente(c.cedula, c.nombre, c.correo)
		if !errors.Is(err, c.esperado) {
			t.Errorf("NuevoCliente(%q,%q,%q): error = %v, se esperaba %v", c.cedula, c.nombre, c.correo, err, c.esperado)
		}
	}
}

func TestCedulaOculta(t *testing.T) {
	c, _ := NuevoCliente("1234567890", "Ana", "ana@correo.com")
	if c.CedulaOculta() != "*******890" {
		t.Errorf("CedulaOculta() = %q", c.CedulaOculta())
	}
}

func clienteYItems() (Cliente, []ItemCarrito) {
	c, _ := NuevoCliente("1234567890", "Ana", "ana@correo.com")
	p := Producto{Codigo: "P01", Nombre: "Gorra", Precio: 8, Stock: 5}
	return c, []ItemCarrito{{Producto: p, Cantidad: 1}}
}

func TestPedidoTransiciones(t *testing.T) {
	c, items := clienteYItems()
	p, err := NuevoPedido(1, c, items, 9.2)
	if err != nil || p.Estado() != Pendiente {
		t.Fatalf("un pedido nuevo debe estar PENDIENTE: %v %v", p.Estado(), err)
	}
	pagado, err := p.ConEstado(Pagado)
	if err != nil || pagado.Estado() != Pagado {
		t.Fatalf("PENDIENTE -> PAGADO debe ser válido: %v", err)
	}
	if p.Estado() != Pendiente {
		t.Error("el pedido original no debe cambiar")
	}
	if _, err := pagado.ConEstado(Pendiente); !errors.Is(err, errores.ErrTransicionInvalida) {
		t.Errorf("PAGADO -> PENDIENTE debe fallar con ErrTransicionInvalida, llegó %v", err)
	}
}

func TestPedidoItemsEsCopiaYNoAceptaVacio(t *testing.T) {
	c, items := clienteYItems()
	p, _ := NuevoPedido(1, c, items, 9.2)
	copia := p.Items()
	copia[0].Cantidad = 100
	if p.Items()[0].Cantidad != 1 {
		t.Error("modificar la copia no debe afectar al pedido")
	}
	if _, err := NuevoPedido(2, c, nil, 0); !errors.Is(err, errores.ErrCarritoVacio) {
		t.Errorf("un pedido sin productos debe fallar con ErrCarritoVacio, llegó %v", err)
	}
}
