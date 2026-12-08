# TiendaFácil (Go)

Sistema de Gestión de E-commerce hecho en Go para la materia de Programación Orientada a Objetos (UIDE, AA2, Etapa 2: Desarrollo del software).

Permite a una tienda pequeña manejar su catálogo, registrar clientes, armar el carrito con descuento e IVA del 15 %, crear pedidos, registrar pagos simulados y ver reportes de ventas.

## Cómo ejecutarlo

Necesitas Go 1.21 o superior.

```bash
go run .          # demostración de todas las funcionalidades
go test ./...     # pruebas unitarias
```

## Módulos (paquetes)

| Paquete    | Qué hace | Estado |
|------------|----------|--------|
| `errores`  | Los errores del sistema (`errors.Is` / `errors.As`) | ✅ Etapa 2 |
| `modelo`   | Los datos: Producto, Cliente, ItemCarrito y Pedido (Cliente y Pedido encapsulados) | ✅ Hecho |
| `catalogo` | Agregar, buscar, filtrar, ordenar y agrupar productos | ✅ Hecho |
| `usuarios` | Registrar clientes validando cédula y correo (devuelve error) | ✅ Hecho |
| `carrito`  | Agregar y quitar productos, descuento e IVA 15 % (devuelve errores) | ✅ Hecho |
| `pedidos`  | Crear el pedido si hay stock, descontar el inventario y confirmar el pago | ✅ Etapa 2 |
| `pagos`    | Pago simulado con tarjeta, transferencia o efectivo (interfaz `MetodoPago`) | ✅ Etapa 2 |
| `reportes` | Total vendido, unidades por producto y stock bajo | ✅ Etapa 2 |
| `main.go`  | Demostración: catálogo, cliente, carrito, pedido, pago, inventario y reportes | ✅ Hecho |

## Avance

- **Etapa 1 (planeación):** modelo, catálogo, usuarios y carrito.
- **Etapa 2 (desarrollo):** pedidos, pagos y reportes, más encapsulación, manejo de errores e interfaces.

## Programación funcional

- **Funciones que reciben funciones:** `catalogo.Filtrar` recibe la condición como función.
- **Funciones que devuelven funciones:** `carrito.Descuento(10)` devuelve una función que quita el 10 %.
- **Funciones anónimas:** en `catalogo.OrdenarPorPrecio` (con `sort.Slice`) y en `reportes.StockBajo`.
- **No se modifican los datos:** `catalogo.Agregar`, `carrito.Agregar`, `carrito.Quitar`, `pedidos.DescontarStock` y `Pedido.ConEstado` devuelven copias nuevas.

## Conceptos de la Etapa 2

- **Encapsulación:** `Cliente` y `Pedido` tienen los campos privados. Solo se crean con `NuevoCliente` y `NuevoPedido` (que validan) y se leen con métodos. El estado de un pedido solo cambia con `ConEstado` (PENDIENTE → PAGADO).
- **Manejo de errores:** las funciones devuelven `error` en lugar de `true/false`. Hay errores simples y uno con datos (`ErrStockInsuficiente`), se agrega contexto con `%w` y se identifican con `errors.Is` / `errors.As`.
- **Interfaces:** `pagos.MetodoPago` (la cumplen `Tarjeta`, `Transferencia` y `Efectivo`), además de `error` (la cumple `ErrStockInsuficiente`) y `fmt.Stringer` (la cumple `Pedido`).
- **Comentarios:** explican las funciones más complejas (`pagos.Pagar`, `pedidos.DescontarStock`, `pedidos.Confirmar`, `carrito.Descuento`).

Solo usa la librería estándar de Go (`fmt`, `strings`, `sort`, `errors`).
