package servicios

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// pedir hace una petición al servidor de prueba y devuelve código y JSON.
func pedir(t *testing.T, srv *httptest.Server, metodo, ruta, cuerpo string) (int, map[string]any, []any) {
	t.Helper()
	req, _ := http.NewRequest(metodo, srv.URL+ruta, strings.NewReader(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var cualquiera any
	json.NewDecoder(res.Body).Decode(&cualquiera)
	obj, _ := cualquiera.(map[string]any)
	arr, _ := cualquiera.([]any)
	return res.StatusCode, obj, arr
}

func TestFlujoCompletoDeServicios(t *testing.T) {
	srv := httptest.NewServer(Rutas(NuevaTienda()))
	defer srv.Close()

	if c, _, arr := pedir(t, srv, "GET", "/api/productos?stock=1", ""); c != 200 || len(arr) != 3 {
		t.Fatalf("listar con stock: %d %v", c, arr)
	}
	if c, obj, _ := pedir(t, srv, "GET", "/api/productos/P01", ""); c != 200 || obj["nombre"] != "Audífonos Bluetooth" {
		t.Fatalf("ver P01: %d %v", c, obj)
	}
	if c, _, _ := pedir(t, srv, "GET", "/api/productos/P99", ""); c != 404 {
		t.Fatalf("P99 debe dar 404, dio %d", c)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/productos", `{"codigo":"P05","nombre":"Teclado","categoria":"Electrónica","precio":35,"stock":4}`); c != 201 {
		t.Fatalf("agregar producto: %d", c)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/clientes", `{"cedula":"123","nombre":"X","correo":"x@y.com"}`); c != 400 {
		t.Fatalf("cédula corta debe dar 400, dio %d", c)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/clientes", `{"cedula":"2200000001","nombre":"Jostin","correo":"jostin@ejemplo.com"}`); c != 201 {
		t.Fatalf("registrar cliente: %d", c)
	}
	items := `"items":[{"codigo":"P01","cantidad":1},{"codigo":"P03","cantidad":2}],"descuento":10`
	if c, obj, _ := pedir(t, srv, "POST", "/api/carrito/cotizar", "{"+items+"}"); c != 200 || obj["total_con_iva"] != 56.93 {
		t.Fatalf("cotizar: %d %v", c, obj)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/carrito/cotizar", `{"items":[{"codigo":"P02","cantidad":5}]}`); c != 409 {
		t.Fatalf("stock insuficiente debe dar 409, dio %d", c)
	}
	if c, obj, _ := pedir(t, srv, "POST", "/api/pedidos", `{"cedula":"2200000001",`+items+"}"); c != 201 || obj["estado"] != "PENDIENTE" {
		t.Fatalf("crear pedido: %d %v", c, obj)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/pedidos/1/pagar", `{"metodo":"efectivo","monto":20}`); c != 409 {
		t.Fatalf("efectivo insuficiente debe dar 409, dio %d", c)
	}
	if c, obj, _ := pedir(t, srv, "POST", "/api/pedidos/1/pagar", `{"metodo":"tarjeta","dato":"4111 1111 1111 1111","titular":"Jostin"}`); c != 200 || obj["estado"] != "PAGADO" {
		t.Fatalf("pagar con tarjeta: %d %v", c, obj)
	}
	if c, _, _ := pedir(t, srv, "POST", "/api/pedidos/1/pagar", `{"metodo":"tarjeta","dato":"4111 1111 1111 1111","titular":"Jostin"}`); c != 409 {
		t.Fatalf("pagar dos veces debe dar 409, dio %d", c)
	}
	if c, _, arr := pedir(t, srv, "GET", "/api/pedidos", ""); c != 200 || len(arr) != 1 {
		t.Fatalf("listar pedidos: %d %v", c, arr)
	}
	if c, obj, _ := pedir(t, srv, "GET", "/api/reportes/ventas", ""); c != 200 || obj["total_vendido"] != 56.93 {
		t.Fatalf("reporte ventas: %d %v", c, obj)
	}
	if c, _, arr := pedir(t, srv, "GET", "/api/reportes/stock-bajo?minimo=5", ""); c != 200 || len(arr) != 3 {
		t.Fatalf("stock bajo: %d %v", c, arr)
	}
}
