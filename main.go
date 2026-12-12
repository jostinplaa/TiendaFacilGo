// TiendaFácil: sistema de gestión de e-commerce.
// Proyecto final: "go run ." muestra la demostración en consola y
// "go run . servidor" publica los 10 servicios web en JSON.
// main.go muestra el avance de la Etapa 2: pedidos, pagos y reportes, con
// encapsulación, manejo de errores e interfaces.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"tiendafacil/carrito"
	"tiendafacil/catalogo"
	"tiendafacil/errores"
	"tiendafacil/modelo"
	"tiendafacil/pagos"
	"tiendafacil/pedidos"
	"tiendafacil/reportes"
	"tiendafacil/servicios"
	"tiendafacil/usuarios"
)

// mostrarError imprime el error y, con errors.Is y errors.As, explica de qué tipo es.
func mostrarError(situacion string, err error) {
	fmt.Printf("  [ERROR] %s: %v\n", situacion, err)

	var stock *errores.ErrStockInsuficiente
	if errors.As(err, &stock) {
		fmt.Printf("          -> faltan %d unidad(es) de %q\n", stock.Solicitado-stock.Disponible, stock.Producto)
	} else if errors.Is(err, errores.ErrCedulaInvalida) {
		fmt.Println("          -> revisa la cédula del cliente")
	} else if errors.Is(err, errores.ErrTarjetaInvalida) {
		fmt.Println("          -> revisa el número de tarjeta")
	}
}

func main() {
	// "go run . servidor" enciende los servicios web en http://localhost:8080
	if len(os.Args) > 1 && os.Args[1] == "servidor" {
		fmt.Println("TiendaFácil: servicios web en http://localhost:8080 (Ctrl + C para salir)")
		if err := http.ListenAndServe(":8080", servicios.Rutas(servicios.NuevaTienda())); err != nil {
			fmt.Println("No se pudo iniciar el servidor:", err)
		}
		return
	}

	// 1. Inventario inicial de la tienda
	inventario := []modelo.Producto{
		{Codigo: "P01", Nombre: "Audífonos Bluetooth", Categoria: "Electrónica", Precio: 25.00, Stock: 10},
		{Codigo: "P02", Nombre: "Mouse inalámbrico", Categoria: "Electrónica", Precio: 12.50, Stock: 3},
		{Codigo: "P03", Nombre: "Camiseta UIDE", Categoria: "Ropa", Precio: 15.00, Stock: 20},
		{Codigo: "P04", Nombre: "Termo de acero", Categoria: "Hogar", Precio: 9.90, Stock: 0},
	}

	fmt.Println("=== 1. Catálogo disponible ===")
	disponibles := catalogo.Filtrar(inventario, catalogo.HayStock)
	for _, p := range catalogo.OrdenarPorPrecio(disponibles) {
		fmt.Printf("%s - %s: $%.2f (quedan %d)\n", p.Codigo, p.Nombre, p.Precio, p.Stock)
	}

	// 2. Registro del cliente: primero con datos malos para ver los errores
	fmt.Println("\n=== 2. Registro del cliente (validaciones) ===")
	_, err := usuarios.Registrar("123", "Jostin Herrera", "jostin@ejemplo.com")
	mostrarError("cédula con pocos dígitos", err)
	_, err = usuarios.Registrar("2200000001", "Jostin Herrera", "jostin-ejemplo.com")
	mostrarError("correo sin @", err)

	cliente, err := usuarios.Registrar("2200000001", "Jostin Herrera", "jostin@ejemplo.com")
	if err != nil {
		mostrarError("registro", err)
		return
	}
	// Los datos del cliente son privados: se leen con métodos (getters)
	fmt.Printf("Cliente registrado: %s | cédula %s | %s\n", cliente.Nombre(), cliente.CedulaOculta(), cliente.Correo())

	// 3. Carrito: 1 audífono y 2 camisetas
	fmt.Println("\n=== 3. Carrito de compras ===")
	audifonos, _ := catalogo.Buscar(inventario, "P01")
	camiseta, _ := catalogo.Buscar(inventario, "P03")
	mouse, _ := catalogo.Buscar(inventario, "P02")

	miCarrito := []modelo.ItemCarrito{}
	miCarrito, _ = carrito.Agregar(miCarrito, audifonos, 1)
	miCarrito, _ = carrito.Agregar(miCarrito, camiseta, 2)

	_, err = carrito.Agregar(miCarrito, mouse, 5) // solo hay 3
	mostrarError("agregar 5 mouse (hay 3)", err)
	_, err = carrito.Agregar(miCarrito, mouse, 0)
	mostrarError("cantidad cero", err)
	_, err = carrito.Quitar(miCarrito, "P99")
	mostrarError("quitar un producto que no está", err)

	total := carrito.Total(miCarrito, carrito.Descuento(10))
	fmt.Printf("Subtotal: $%.2f\n", carrito.Subtotal(miCarrito))
	fmt.Printf("Total con 10%% de descuento + IVA 15%%: $%.2f\n", total)

	// 4. Pedido y pago
	fmt.Println("\n=== 4. Pedido y pago ===")
	_, err = pedidos.Crear(1, cliente, []modelo.ItemCarrito{}, 0)
	mostrarError("pedido con carrito vacío", err)

	pedido, err := pedidos.Crear(1, cliente, miCarrito, total)
	if err != nil {
		mostrarError("crear pedido", err)
		return
	}
	fmt.Println(pedido) // usa el método String del pedido

	// Las formas de pago cumplen la interfaz pagos.MetodoPago
	_, err = pagos.NuevaTarjeta("1234 5678", "Jostin Herrera")
	mostrarError("tarjeta con pocos dígitos", err)

	efectivo, _ := pagos.NuevoEfectivo(20)
	_, _, err = pedidos.Confirmar(inventario, pedido, efectivo)
	mostrarError("pago en efectivo insuficiente", err)

	tarjeta, _ := pagos.NuevaTarjeta("4111 1111 1111 1111", "Jostin Herrera")
	pagado, inventarioNuevo, err := pedidos.Confirmar(inventario, pedido, tarjeta)
	if err != nil {
		mostrarError("pago con tarjeta", err)
		return
	}
	fmt.Printf("Pago aprobado con %s %s\n", tarjeta.Nombre(), tarjeta.Enmascarada())
	fmt.Println(pagado)
	fmt.Println("El pedido original sigue en estado:", pedido.Estado())

	_, _, err = pedidos.Confirmar(inventarioNuevo, pagado, tarjeta)
	mostrarError("pagar dos veces el mismo pedido", err)

	// 5. Inventario después de la venta
	fmt.Println("\n=== 5. Inventario después de la venta ===")
	for _, p := range inventarioNuevo {
		fmt.Printf("%s - %s: quedan %d\n", p.Codigo, p.Nombre, p.Stock)
	}

	// 6. Un segundo pedido que pide más de lo que queda
	fmt.Println("\n=== 6. Stock insuficiente ===")
	itemsMouse := []modelo.ItemCarrito{{Producto: mouse, Cantidad: 4}} // se salta carrito.Agregar a propósito
	_, err = pedidos.Crear(2, cliente, itemsMouse, 50)
	mostrarError("pedido de 4 mouse (hay 3)", err)

	// 7. Reportes
	fmt.Println("\n=== 7. Reportes ===")
	todos := []modelo.Pedido{pagado}
	fmt.Printf("Total vendido: $%.2f\n", reportes.TotalVendido(todos))

	unidades := reportes.UnidadesPorProducto(todos)
	nombres := []string{}
	for nombre := range unidades {
		nombres = append(nombres, nombre)
	}
	sort.Strings(nombres)
	for _, nombre := range nombres {
		fmt.Printf("%s: %d unidad(es) vendida(s)\n", nombre, unidades[nombre])
	}

	fmt.Println("Stock bajo (menos de 5 unidades):")
	for _, p := range reportes.StockBajo(inventarioNuevo, 5) {
		fmt.Printf("- %s (quedan %d)\n", p.Nombre, p.Stock)
	}
}
