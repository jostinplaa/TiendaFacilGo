// Paquete reportes: genera indicadores de ventas e inventario mediante funciones
// puras, reutilización de catalogo.Filtrar y la interfaz GeneradorReporte.
package reportes

import (
	"fmt"
	"sort"
	"strings"
	"tiendafacil/catalogo"
	"tiendafacil/modelo"
)

// GeneradorReporte define una interfaz común para construir y mostrar distintos
// reportes gerenciales de forma polimórfica.
type GeneradorReporte interface {
	Titulo() string
	Generar() string
}

// TotalVendido acumula únicamente los pedidos cuyo estado es PAGADO.
// Los pedidos PENDIENTE o CANCELADO se excluyen para evitar inflar las ventas reales.
func TotalVendido(pedidos []modelo.Pedido) float64 {
	total := 0.0
	for _, p := range pedidos {
		if p.Estado() == modelo.Pagado {
			total += p.Total()
		}
	}
	return total
}

// UnidadesPorProducto utiliza un mapa (map[string]int) para acumular en O(1)
// amortizado cuántas unidades se vendieron de cada producto en pedidos PAGADOS.
func UnidadesPorProducto(pedidos []modelo.Pedido) map[string]int {
	unidades := make(map[string]int)
	for _, p := range pedidos {
		if p.Estado() != modelo.Pagado {
			continue
		}
		for _, item := range p.Items() {
			codigo := item.Producto().Codigo()
			unidades[codigo] += item.Cantidad()
		}
	}
	return unidades
}

// StockBajo reutiliza catalogo.Filtrar pasándole una clausura (función anónima)
// que selecciona los productos cuyo stock es menor o igual al umbral mínimo.
func StockBajo(inventario []modelo.Producto, minimo int) ([]modelo.Producto, error) {
	if minimo < 0 {
		return nil, modelo.NuevoErrorNegocio("reportes", "StockBajo", "el umbral mínimo no puede ser negativo", modelo.ErrStockNegativo)
	}
	resultado := catalogo.Filtrar(inventario, func(p modelo.Producto) bool {
		return p.Stock() <= minimo
	})
	return resultado, nil
}

// ReporteVentas encapsula la lista de pedidos para generar el resumen financiero.
type ReporteVentas struct {
	pedidos []modelo.Pedido
}

// NuevoReporteVentas crea un reporte con copia defensiva de los pedidos.
func NuevoReporteVentas(pedidos []modelo.Pedido) ReporteVentas {
	copia := make([]modelo.Pedido, len(pedidos))
	copy(copia, pedidos)
	return ReporteVentas{pedidos: copia}
}

// Titulo retorna el encabezado del reporte financiero.
func (ReporteVentas) Titulo() string { return "Reporte de Ventas Totales" }

// Generar calcula totales de pedidos pagados vs pendientes y construye el texto.
func (r ReporteVentas) Generar() string {
	pagados := 0
	pendientes := 0
	for _, p := range r.pedidos {
		switch p.Estado() {
		case modelo.Pagado:
			pagados++
		case modelo.Pendiente:
			pendientes++
		}
	}
	return fmt.Sprintf("%s\n- Pedidos pagados: %d\n- Pedidos pendientes: %d\n- Total recaudado (IVA incl.): $%.2f",
		r.Titulo(), pagados, pendientes, TotalVendido(r.pedidos))
}

// ReporteProductos encapsula pedidos e inventario para detallar unidades vendidas.
type ReporteProductos struct {
	pedidos    []modelo.Pedido
	inventario []modelo.Producto
}

// NuevoReporteProductos construye el reporte de rotación de productos.
func NuevoReporteProductos(pedidos []modelo.Pedido, inventario []modelo.Producto) ReporteProductos {
	copiaPed := make([]modelo.Pedido, len(pedidos))
	copy(copiaPed, pedidos)
	copiaInv := make([]modelo.Producto, len(inventario))
	copy(copiaInv, inventario)
	return ReporteProductos{pedidos: copiaPed, inventario: copiaInv}
}

// Titulo retorna el encabezado del reporte por producto.
func (ReporteProductos) Titulo() string { return "Unidades Vendidas por Producto" }

// Generar ordena los códigos alfabéticamente para producir una salida determinista.
func (r ReporteProductos) Generar() string {
	conteo := UnidadesPorProducto(r.pedidos)
	if len(conteo) == 0 {
		return r.Titulo() + "\n- Sin ventas registradas todavía."
	}

	nombres := make(map[string]string, len(r.inventario))
	for _, p := range r.inventario {
		nombres[p.Codigo()] = p.Nombre()
	}

	codigos := make([]string, 0, len(conteo))
	for cod := range conteo {
		codigos = append(codigos, cod)
	}
	sort.Strings(codigos)

	var sb strings.Builder
	sb.WriteString(r.Titulo())
	for _, cod := range codigos {
		nombre := nombres[cod]
		if nombre == "" {
			nombre = cod
		}
		sb.WriteString(fmt.Sprintf("\n- %s (%s): %d unidad(es)", cod, nombre, conteo[cod]))
	}
	return sb.String()
}

// ReporteStockBajo encapsula el inventario y el umbral de alerta de reposición.
type ReporteStockBajo struct {
	inventario []modelo.Producto
	minimo     int
}

// NuevoReporteStockBajo valida el umbral mínimo antes de crear el reporte.
func NuevoReporteStockBajo(inventario []modelo.Producto, minimo int) (ReporteStockBajo, error) {
	if minimo < 0 {
		return ReporteStockBajo{}, modelo.NuevoErrorNegocio("reportes", "NuevoReporteStockBajo", "umbral negativo", modelo.ErrStockNegativo)
	}
	copia := make([]modelo.Producto, len(inventario))
	copy(copia, inventario)
	return ReporteStockBajo{inventario: copia, minimo: minimo}, nil
}

// Titulo retorna el encabezado de alertas de inventario.
func (r ReporteStockBajo) Titulo() string {
	return fmt.Sprintf("Alertas de Stock Bajo (<= %d unidades)", r.minimo)
}

// Generar lista los productos que requieren reposición inmediata.
func (r ReporteStockBajo) Generar() string {
	bajos, err := StockBajo(r.inventario, r.minimo)
	if err != nil {
		return fmt.Sprintf("%s\n- Error generando reporte: %v", r.Titulo(), err)
	}
	if len(bajos) == 0 {
		return r.Titulo() + "\n- Todo el inventario supera el mínimo."
	}
	var sb strings.Builder
	sb.WriteString(r.Titulo())
	for _, p := range bajos {
		sb.WriteString(fmt.Sprintf("\n- %s (%s): %d en stock", p.Codigo(), p.Nombre(), p.Stock()))
	}
	return sb.String()
}

// ExportarTodos recorre de forma polimórfica cualquier conjunto de reportes
// que implementen la interfaz GeneradorReporte.
func ExportarTodos(generadores ...GeneradorReporte) string {
	secciones := make([]string, 0, len(generadores))
	for _, g := range generadores {
		if g != nil {
			secciones = append(secciones, g.Generar())
		}
	}
	return strings.Join(secciones, "\n\n")
}
