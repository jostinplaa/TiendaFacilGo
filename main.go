// TiendaFácil: Sistema de Gestión de E-commerce (Etapa 2 - POO en Go).
// Demuestra encapsulación, interfaces, manejo explícito de errores y
// estructuras de datos aplicadas al ciclo completo de venta en consola.
package main

import (
	"errors"
	"fmt"
	"tiendafacil/carrito"
	"tiendafacil/catalogo"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
	"tiendafacil/pedidos"
	"tiendafacil/reportes"
	"tiendafacil/usuarios"
)

func main() {
	fmt.Println("====================================================")
	fmt.Println("   TiendaFácil Go - Etapa 2 (POO, Interfaces, Error)")
	fmt.Println("====================================================")

	// 1. Inicializar productos mediante constructores encapsulados
	p1, err := modelo.NuevoProducto("P01", "Audífonos Bluetooth", "Electrónica", 25.00, 10)
	if err != nil {
		fmt.Println("Error creando P01:", err)
		return
	}
	p2, _ := modelo.NuevoProducto("P02", "Mouse inalámbrico", "Electrónica", 12.50, 3)
	p3, _ := modelo.NuevoProducto("P03", "Camiseta UIDE", "Ropa", 15.00, 20)
	p4, _ := modelo.NuevoProducto("P04", "Termo de acero", "Hogar", 9.90, 2)

	cat, err := catalogo.NuevoCatalogo(p1, p2, p3, p4)
	if err != nil {
		fmt.Println("Error inicializando catálogo:", err)
		return
	}

	// Demostración de validación encapsulada: precio negativo rechazado
	if _, errInv := modelo.NuevoProducto("P99", "Producto Inválido", "Varios", -5.00, 1); errInv != nil {
		fmt.Printf("\n[Validación controlada] Rechazado producto inválido -> %v (ErrPrecioInvalido=%v)\n",
			errInv, errors.Is(errInv, modelo.ErrPrecioInvalido))
	}

	// 2. Consultar catálogo con funciones de orden superior
	fmt.Println("\n=== 1. Catálogo disponible ordenado por precio ===")
	disponibles := catalogo.Filtrar(cat.Listar(), catalogo.HayStock)
	for _, p := range catalogo.OrdenarPorPrecio(disponibles) {
		fmt.Println("-", p)
	}

	// 3. Registrar clientes usando RepositorioClientes (encapsulado en mapa)
	fmt.Println("\n=== 2. Registro de clientes ===")
	var repoClientes usuarios.RepositorioClientes = usuarios.NuevoRegistroClientes()

	if _, errCed := repoClientes.Registrar("1234", "Usuario Inválido", "malcorreo"); errCed != nil {
		fmt.Printf("[Error controlado] Registro fallido -> %v\n", errCed)
	}

	cliente1, err := repoClientes.Registrar("2200000001", "Jostin Herrera", "jostin@ejemplo.com")
	if err != nil {
		fmt.Println("Error registrando cliente 1:", err)
		return
	}
	cliente2, err := repoClientes.Registrar("2200000002", "María López", "maria@ejemplo.com")
	if err != nil {
		fmt.Println("Error registrando cliente 2:", err)
		return
	}
	fmt.Println("Cliente 1:", cliente1)
	fmt.Println("Cliente 2:", cliente2)

	// 4. Armar carrito encapsulado y validar límites de stock
	fmt.Println("\n=== 3. Carrito de compras y descuentos ===")
	miCarrito := carrito.NuevoCarrito()
	audifonos, _ := cat.Buscar("P01")
	camiseta, _ := cat.Buscar("P03")
	mouse, _ := cat.Buscar("P02")

	_ = miCarrito.Agregar(audifonos, 1)
	_ = miCarrito.Agregar(camiseta, 2)

	// Intento controlado de agregar más stock del disponible
	if errStock := miCarrito.Agregar(mouse, 50); errStock != nil {
		fmt.Printf("[Error controlado] Límite de stock -> %v (ErrStockInsuficiente=%v)\n",
			errStock, errors.Is(errStock, modelo.ErrStockInsuficiente))
	}

	estrategiaDesc, _ := carrito.NuevoDescuentoPorcentaje(10)
	resumen, err := miCarrito.CalcularResumen(estrategiaDesc)
	if err != nil {
		fmt.Println("Error calculando resumen:", err)
		return
	}
	fmt.Printf("Subtotal: $%.2f | %s: -$%.2f | IVA (15%%): $%.2f | Total: $%.2f\n",
		resumen.Subtotal, estrategiaDesc.Nombre(), resumen.Descuento, resumen.IVA, resumen.Total)

	// 5. Emitir pedidos mediante GestorPedidos (inyectando interfaz RepositorioProductos)
	fmt.Println("\n=== 4. Emisión de pedidos y descuento de stock ===")
	gestor, err := pedidos.NuevoGestorPedidos(cat)
	if err != nil {
		fmt.Println("Error iniciando gestor:", err)
		return
	}

	pedido1, err := gestor.EmitirPedido(cliente1, miCarrito, estrategiaDesc)
	if err != nil {
		fmt.Println("Error emitiendo pedido 1:", err)
		return
	}
	fmt.Println("Creado:", pedido1)

	// Segundo pedido (cliente 2 compra 2 mouses, dejando solo 1 en stock)
	carrito2 := carrito.NuevoCarrito()
	_ = carrito2.Agregar(mouse, 2)
	pedido2, err := gestor.EmitirPedido(cliente2, carrito2, carrito.SinDescuento{})
	if err != nil {
		fmt.Println("Error emitiendo pedido 2:", err)
		return
	}
	fmt.Println("Creado:", pedido2)

	// Tercer pedido que queda PENDIENTE (para comprobar que reportes solo suma PAGADOS)
	carrito3 := carrito.NuevoCarrito()
	termo, _ := cat.Buscar("P04")
	_ = carrito3.Agregar(termo, 1)
	pedido3, err := gestor.EmitirPedido(cliente1, carrito3, carrito.SinDescuento{})
	if err != nil {
		fmt.Println("Error emitiendo pedido 3:", err)
		return
	}
	fmt.Println("Creado (quedará pendiente):", pedido3)

	// 6. Procesar pagos polimórficos con interfaz MetodoPago
	fmt.Println("\n=== 5. Pagos con interfaces y manejo de errores ===")
	procesador := pagos.NuevoProcesadorPagos()

	// Fallo controlado con tarjeta inválida
	if _, errPago := procesador.Pagar(&pedido1, "TARJETA", "1234-5678"); errPago != nil {
		fmt.Printf("[Error controlado] Pago rechazado -> %v\n", errPago)
	}

	// Pago válido con tarjeta (enmascaramiento LOPDP)
	comp1, err := procesador.Pagar(&pedido1, "TARJETA", "4532 1234 5678 9012")
	if err != nil {
		fmt.Println("Error pagando pedido 1:", err)
		return
	}
	_ = gestor.ActualizarPedido(pedido1)
	fmt.Println("Pago 1:", comp1)

	// Intento controlado de doble pago
	if _, errDoble := procesador.Pagar(&pedido1, "EFECTIVO", "EXACTO"); errDoble != nil {
		fmt.Printf("[Error controlado] Doble cobro bloqueado -> %v\n", errDoble)
	}

	// Pago válido en efectivo con cálculo de vuelto
	comp2, err := procesador.Pagar(&pedido2, "EFECTIVO", "30.00")
	if err != nil {
		fmt.Println("Error pagando pedido 2:", err)
		return
	}
	_ = gestor.ActualizarPedido(pedido2)
	fmt.Println("Pago 2:", comp2)

	// 7. Reportes gerenciales polimórficos (GeneradorReporte)
	fmt.Println("\n=== 6. Reportes gerenciales ===")
	repVentas := reportes.NuevoReporteVentas(gestor.Historial())
	repProductos := reportes.NuevoReporteProductos(gestor.Historial(), cat.Listar())
	repStock, err := reportes.NuevoReporteStockBajo(cat.Listar(), 2)
	if err != nil {
		fmt.Println("Error creando reporte de stock:", err)
		return
	}

	fmt.Println(reportes.ExportarTodos(repVentas, repProductos, repStock))
}
