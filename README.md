# TiendaFácil · Sistema de Gestión de E-commerce en Go

**Proyecto final de Programación Orientada a Objetos (1-SIN-3A) · UIDE**

| Dato | Detalle |
|------|---------|
| Integrante | Jostin Johao Herrera Alvarez |
| Carrera | Ingeniería en Software · Modalidad en línea |
| Docente | Héctor Guillermo Avalos Silva |
| Período | II-ENL-M-2026 |
| Fecha | 13 de diciembre de 2026 |
| Lenguaje | Go (solo librería estándar) |

## Objetivo del programa

Ayudar a los negocios pequeños (por ejemplo, de El Coca) que hoy reciben pedidos por WhatsApp y los anotan en cuadernos, a ordenar su venta: catálogo de productos, registro de clientes, carrito con descuento e IVA del 15 %, pedidos con control de stock, pagos simulados y reportes. Además, el sistema se publica como **servicios web en JSON** para que en el futuro lo use una página web o una app móvil.

## Cómo ejecutarlo

Necesitas Go 1.22 o superior.

```bash
go run .            # demostración completa en la consola
go run . servidor   # enciende los servicios web en http://localhost:8080
go test ./...       # pruebas unitarias
```

Con el servidor encendido, abre **http://localhost:8080** en el navegador: hay un panel para probar cada servicio con un botón.

## Servicios web (Unidad 4)

Todos reciben y devuelven **JSON** (serialización con `encoding/json`).

| # | Método y ruta | Qué hace |
|---|---------------|----------|
| 1 | `GET /api/productos?categoria=&stock=1` | Lista el catálogo (con filtros) |
| 2 | `GET /api/productos/{codigo}` | Muestra un producto |
| 3 | `POST /api/productos` | Agrega un producto |
| 4 | `POST /api/clientes` | Registra un cliente (valida cédula y correo) |
| 5 | `POST /api/carrito/cotizar` | Calcula subtotal y total con descuento e IVA |
| 6 | `POST /api/pedidos` | Crea un pedido si hay stock |
| 7 | `POST /api/pedidos/{numero}/pagar` | Paga con tarjeta, transferencia o efectivo |
| 8 | `GET /api/pedidos` | Lista los pedidos |
| 9 | `GET /api/reportes/ventas` | Total vendido y unidades por producto |
| 10 | `GET /api/reportes/stock-bajo?minimo=5` | Productos con poco stock |

Los errores también llegan en JSON con su código HTTP: `400` datos inválidos, `404` no encontrado, `409` regla de negocio (sin stock, pago insuficiente, pedido ya pagado).

## Módulos (paquetes)

| Paquete | Qué hace | Unidad |
|---------|----------|--------|
| `modelo` | Producto, Cliente, ItemCarrito y Pedido (Cliente y Pedido encapsulados) | 1 y 3 |
| `catalogo` | Agregar, buscar, filtrar, ordenar y agrupar productos | 1 |
| `usuarios` | Registrar clientes validando cédula y correo | 1 |
| `carrito` | Agregar/quitar, descuento como función, IVA 15 % | 1 y 2 |
| `pedidos` | Crear pedido, verificar y descontar stock, confirmar el pago | 2 |
| `pagos` | Interfaz `MetodoPago`: tarjeta, transferencia y efectivo | 2 y 3 |
| `reportes` | Total vendido, unidades por producto y stock bajo | 2 |
| `errores` | Errores del sistema (`errors.Is` / `errors.As`) | 3 |
| `servicios` | 10 servicios web REST con JSON y panel de prueba | 4 |

## Conocimientos de las 4 unidades

- **Unidad 1 · Programación funcional:** `catalogo.Filtrar` recibe funciones, `carrito.Descuento` devuelve una función (clausura), y las funciones devuelven listas nuevas sin modificar las originales.
- **Unidad 2 · Desarrollo del sistema:** pedidos, pagos y reportes integrados en el ciclo completo de una venta.
- **Unidad 3 · Encapsulación, errores e interfaces:** campos privados con constructores que validan, errores con contexto (`%w`) y la interfaz `MetodoPago`.
- **Unidad 4 · Servicios web:** paquete `servicios` con `net/http`, rutas con parámetros y serialización JSON. La `Tienda` usa `sync.Mutex` porque el servidor atiende varias peticiones a la vez.
