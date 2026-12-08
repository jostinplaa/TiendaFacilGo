# TiendaFácil (Go) — Etapa 2

Sistema de Gestión de E-commerce desarrollado en Go para la asignatura **Programación Orientada a Objetos (UIDE, Aprendizaje Autónomo 2)**.

Integra la base funcional de la Etapa 1 (funciones puras, clausuras, funciones de orden superior e inmutabilidad) con los pilares de la Etapa 2: **estructuras de datos aplicadas, encapsulación mediante atributos no exportados, interfaces polimórficas y manejo explícito de errores (`error`, `errors.Is`, `ErrorNegocio`)**.

## Cómo ejecutarlo y probarlo

Requiere Go 1.21 o superior:

```bash
go run .
go test -v ./...
```

## Arquitectura de módulos (paquetes)

| Paquete | Responsabilidad | Conceptos clave aplicados | Estado |
|---|---|---|---|
| `modelo` | Entidades del dominio (`Producto`, `Cliente`, `ItemCarrito`, `Pedido`) y errores tipados | Encapsulación (campos en minúscula), interfaz `Validable`, `fmt.Stringer`, `ErrorNegocio` (`Unwrap`) | ✅ Completo |
| `catalogo` | Gestión de inventario | Interfaz `RepositorioProductos`, struct `Catalogo`, funciones de orden superior (`Filtrar`, `OrdenarPorPrecio`), mapas (`AgruparPorCategoria`) | ✅ Completo |
| `usuarios` | Registro y validación de clientes | Interfaz `RepositorioClientes`, struct `RegistroClientes` con `map[string]Cliente` ($O(1)$) | ✅ Completo |
| `carrito` | Selección de ítems, descuentos e IVA (15 %) | Interfaz `EstrategiaDescuento` (`DescuentoPorcentaje`, `SinDescuento`, `DescuentoFuncion`), struct `Carrito` | ✅ Completo |
| `pedidos` | Emisión de pedidos y descuento atómico de stock | `GestorPedidos` acoplado a `RepositorioProductos`, validación en dos fases con `map[string]int`, inmutabilidad | ✅ Completo |
| `pagos` | Cobro simulado y emisión de comprobantes | Interfaz `MetodoPago` (`PagoTarjeta`, `PagoTransferencia`, `PagoEfectivo`), despacho polimórfico en `ProcesadorPagos`, enmascaramiento LOPDP | ✅ Completo |
| `reportes` | Métricas de ventas y alertas de reposición | Interfaz `GeneradorReporte` (`ReporteVentas`, `ReporteProductos`, `ReporteStockBajo`), reutilización de `catalogo.Filtrar` | ✅ Completo |
| `main.go` | Flujo completo y pruebas de errores controlados | Demostración de casos válidos y rechazo controlado de errores | ✅ Completo |

Solo utiliza la librería estándar de Go (`errors`, `fmt`, `sort`, `strconv`, `strings`, `testing`).
