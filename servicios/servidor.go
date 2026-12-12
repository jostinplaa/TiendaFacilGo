package servicios

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"tiendafacil/errores"
	"tiendafacil/pagos"
	"tiendafacil/reportes"
)

//go:embed panel.html
var panelHTML []byte

// Rutas registra los 10 servicios web y el panel de prueba.
// Usa los patrones de net/http de Go 1.22+ ("MÉTODO /ruta/{parametro}").
func Rutas(t *Tienda) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(panelHTML)
	})
	mux.HandleFunc("GET /api/productos", t.listarProductos)            // 1
	mux.HandleFunc("GET /api/productos/{codigo}", t.verProducto)       // 2
	mux.HandleFunc("POST /api/productos", t.crearProducto)             // 3
	mux.HandleFunc("POST /api/clientes", t.registrarCliente)           // 4
	mux.HandleFunc("POST /api/carrito/cotizar", t.cotizar)             // 5
	mux.HandleFunc("POST /api/pedidos", t.crearPedido)                 // 6
	mux.HandleFunc("POST /api/pedidos/{numero}/pagar", t.pagarPedido)  // 7
	mux.HandleFunc("GET /api/pedidos", t.listarPedidos)                // 8
	mux.HandleFunc("GET /api/reportes/ventas", t.reporteVentas)        // 9
	mux.HandleFunc("GET /api/reportes/stock-bajo", t.reporteStockBajo) // 10
	return mux
}

// responder serializa cualquier valor a JSON con el código HTTP indicado.
func responder(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

// responderError convierte un error de Go en una respuesta JSON.
// Usa errors.Is / errors.As para elegir el código HTTP correcto.
func responderError(w http.ResponseWriter, err error) {
	codigo := http.StatusBadRequest // 400: datos mal enviados
	var stock *errores.ErrStockInsuficiente
	switch {
	case errors.Is(err, errores.ErrProductoNoEncontrado):
		codigo = http.StatusNotFound // 404
	case errors.As(err, &stock), errors.Is(err, errores.ErrMontoInsuficiente), errors.Is(err, errores.ErrPedidoNoPendiente):
		codigo = http.StatusConflict // 409: la regla de negocio no lo permite
	}
	responder(w, codigo, map[string]string{"error": err.Error()})
}

// leerJSON deserializa el cuerpo de la petición en el destino.
func leerJSON(r *http.Request, destino any) error {
	if err := json.NewDecoder(r.Body).Decode(destino); err != nil {
		return errors.New("JSON inválido: " + err.Error())
	}
	return nil
}

// 1. GET /api/productos?categoria=Ropa&stock=1
func (t *Tienda) listarProductos(w http.ResponseWriter, r *http.Request) {
	lista := t.Productos(r.URL.Query().Get("categoria"), r.URL.Query().Get("stock") == "1")
	responder(w, http.StatusOK, aProductosJSON(lista))
}

// 2. GET /api/productos/P01
func (t *Tienda) verProducto(w http.ResponseWriter, r *http.Request) {
	p, err := t.Producto(r.PathValue("codigo"))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aProductoJSON(p))
}

// 3. POST /api/productos  {"codigo":"P05","nombre":"...","categoria":"...","precio":5,"stock":4}
func (t *Tienda) crearProducto(w http.ResponseWriter, r *http.Request) {
	var p ProductoJSON
	if err := leerJSON(r, &p); err != nil {
		responderError(w, err)
		return
	}
	nuevo, err := t.AgregarProducto(aProducto(p))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aProductoJSON(nuevo))
}

// 4. POST /api/clientes  {"cedula":"2200000001","nombre":"...","correo":"..."}
func (t *Tienda) registrarCliente(w http.ResponseWriter, r *http.Request) {
	var d struct{ Cedula, Nombre, Correo string }
	if err := leerJSON(r, &d); err != nil {
		responderError(w, err)
		return
	}
	c, err := t.RegistrarCliente(d.Cedula, d.Nombre, d.Correo)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aClienteJSON(c))
}

type peticionCarrito struct {
	Cedula    string        `json:"cedula"`
	Items     []LineaPedido `json:"items"`
	Descuento float64       `json:"descuento"`
}

// 5. POST /api/carrito/cotizar  {"items":[{"codigo":"P01","cantidad":1}],"descuento":10}
func (t *Tienda) cotizar(w http.ResponseWriter, r *http.Request) {
	var d peticionCarrito
	if err := leerJSON(r, &d); err != nil {
		responderError(w, err)
		return
	}
	sub, total, err := t.CotizarCarrito(d.Items, d.Descuento)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, map[string]float64{"subtotal": redondear(sub), "descuento": d.Descuento, "total_con_iva": redondear(total)})
}

// 6. POST /api/pedidos  {"cedula":"...","items":[...],"descuento":10}
func (t *Tienda) crearPedido(w http.ResponseWriter, r *http.Request) {
	var d peticionCarrito
	if err := leerJSON(r, &d); err != nil {
		responderError(w, err)
		return
	}
	p, err := t.CrearPedido(d.Cedula, d.Items, d.Descuento)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aPedidoJSON(p))
}

// 7. POST /api/pedidos/1/pagar  {"metodo":"tarjeta","dato":"4111 1111 1111 1111","titular":"..."}
// Según "metodo" se construye una Tarjeta, Transferencia o Efectivo; los tres
// cumplen la interfaz pagos.MetodoPago, así PagarPedido no necesita saber cuál es.
func (t *Tienda) pagarPedido(w http.ResponseWriter, r *http.Request) {
	numero, err := strconv.Atoi(r.PathValue("numero"))
	if err != nil {
		responderError(w, errors.New("número de pedido inválido"))
		return
	}
	var d struct {
		Metodo, Dato, Titular string
		Monto                 float64
	}
	if err := leerJSON(r, &d); err != nil {
		responderError(w, err)
		return
	}
	var metodo pagos.MetodoPago
	switch d.Metodo {
	case "tarjeta":
		metodo, err = pagos.NuevaTarjeta(d.Dato, d.Titular)
	case "transferencia":
		metodo, err = pagos.NuevaTransferencia(d.Dato)
	case "efectivo":
		metodo, err = pagos.NuevoEfectivo(d.Monto)
	default:
		err = errores.ErrMetodoPagoInvalido
	}
	if err != nil {
		responderError(w, err)
		return
	}
	p, err := t.PagarPedido(numero, metodo)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aPedidoJSON(p))
}

// 8. GET /api/pedidos
func (t *Tienda) listarPedidos(w http.ResponseWriter, r *http.Request) {
	lista := []PedidoJSON{}
	for _, p := range t.Pedidos() {
		lista = append(lista, aPedidoJSON(p))
	}
	responder(w, http.StatusOK, lista)
}

// 9. GET /api/reportes/ventas
func (t *Tienda) reporteVentas(w http.ResponseWriter, r *http.Request) {
	todos := t.Pedidos()
	responder(w, http.StatusOK, map[string]any{
		"total_vendido":         redondear(reportes.TotalVendido(todos)),
		"unidades_por_producto": reportes.UnidadesPorProducto(todos),
		"cantidad_pedidos":      len(todos),
	})
}

// 10. GET /api/reportes/stock-bajo?minimo=5
func (t *Tienda) reporteStockBajo(w http.ResponseWriter, r *http.Request) {
	minimo, err := strconv.Atoi(r.URL.Query().Get("minimo"))
	if err != nil {
		minimo = 5
	}
	responder(w, http.StatusOK, aProductosJSON(reportes.StockBajo(t.Inventario(), minimo)))
}
