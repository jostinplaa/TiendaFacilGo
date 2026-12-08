// Paquete pagos: implementa pagos simulados aplicando polimorfismo mediante
// la interfaz MetodoPago, encapsulación de comprobantes y manejo estricto de errores.
package pagos

import (
	"fmt"
	"strconv"
	"strings"
	"tiendafacil/modelo"
)

// MetodoPago define el contrato polimórfico que debe cumplir cualquier medio de pago.
// Permite incorporar nuevos métodos (ej. DeUna, PayPal, Billetera Móvil) sin
// modificar la lógica del ProcesadorPagos ni del paquete pedidos.
type MetodoPago interface {
	Nombre() string
	Validar(dato string) error
	Procesar(monto float64, dato string) (Comprobante, error)
}

// Comprobante encapsula la evidencia del pago realizado sin exponer datos
// sensibles completos (en cumplimiento de la LOPDP del Ecuador).
type Comprobante struct {
	metodo     string
	referencia string
	monto      float64
	vuelto     float64
}

// Metodo retorna el nombre del método utilizado.
func (c Comprobante) Metodo() string { return c.metodo }

// Referencia retorna la referencia validada o enmascarada del pago.
func (c Comprobante) Referencia() string { return c.referencia }

// Monto retorna el valor cobrado.
func (c Comprobante) Monto() float64 { return c.monto }

// Vuelto retorna el cambio en efectivo (0 para tarjeta o transferencia).
func (c Comprobante) Vuelto() float64 { return c.vuelto }

// String implementa fmt.Stringer para imprimir el comprobante de forma legible.
func (c Comprobante) String() string {
	if c.vuelto > 0 {
		return fmt.Sprintf("Comprobante [%s] Ref: %s | Monto: $%.2f | Vuelto: $%.2f",
			c.metodo, c.referencia, c.monto, c.vuelto)
	}
	return fmt.Sprintf("Comprobante [%s] Ref: %s | Monto: $%.2f", c.metodo, c.referencia, c.monto)
}

// PagoTarjeta valida tarjetas de 16 dígitos (ignorando espacios y guiones) y
// enmascara los primeros 12 dígitos en el comprobante.
type PagoTarjeta struct{}

// Nombre identifica este método como TARJETA.
func (PagoTarjeta) Nombre() string { return "TARJETA" }

// limpiarNumeroTarjeta elimina espacios y guiones sin alterar el texto original.
func limpiarNumeroTarjeta(dato string) string {
	sinEspacios := strings.ReplaceAll(strings.TrimSpace(dato), " ", "")
	return strings.ReplaceAll(sinEspacios, "-", "")
}

// Validar comprueba que la tarjeta tenga exactamente 16 dígitos ASCII numéricos.
func (PagoTarjeta) Validar(dato string) error {
	limpio := limpiarNumeroTarjeta(dato)
	if len(limpio) != 16 {
		return modelo.NuevoErrorNegocio(
			"pagos",
			"PagoTarjeta.Validar",
			"la tarjeta debe tener 16 dígitos",
			modelo.ErrDatoPagoInvalido,
		)
	}
	for _, ch := range limpio {
		if ch < '0' || ch > '9' {
			return modelo.NuevoErrorNegocio(
				"pagos",
				"PagoTarjeta.Validar",
				"la tarjeta solo puede contener números",
				modelo.ErrDatoPagoInvalido,
			)
		}
	}
	return nil
}

// Procesar valida monto y tarjeta, y genera un comprobante con los dígitos enmascarados.
func (p PagoTarjeta) Procesar(monto float64, dato string) (Comprobante, error) {
	if monto <= 0 {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "PagoTarjeta.Procesar", "monto inválido", modelo.ErrMontoInvalido)
	}
	if err := p.Validar(dato); err != nil {
		return Comprobante{}, err
	}
	limpio := limpiarNumeroTarjeta(dato)
	enmascarada := "**** **** **** " + limpio[12:]
	return Comprobante{
		metodo:     p.Nombre(),
		referencia: enmascarada,
		monto:      monto,
		vuelto:     0,
	}, nil
}

// PagoTransferencia valida comprobantes bancarios de al menos 6 caracteres.
type PagoTransferencia struct{}

// Nombre identifica este método como TRANSFERENCIA.
func (PagoTransferencia) Nombre() string { return "TRANSFERENCIA" }

// Validar exige un número de comprobante no vacío con longitud mínima de 6 caracteres.
func (PagoTransferencia) Validar(dato string) error {
	ref := strings.TrimSpace(dato)
	if len(ref) < 6 {
		return modelo.NuevoErrorNegocio(
			"pagos",
			"PagoTransferencia.Validar",
			"el comprobante debe tener al menos 6 caracteres",
			modelo.ErrDatoPagoInvalido,
		)
	}
	return nil
}

// Procesar valida el comprobante y registra el pago por transferencia.
func (p PagoTransferencia) Procesar(monto float64, dato string) (Comprobante, error) {
	if monto <= 0 {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "PagoTransferencia.Procesar", "monto inválido", modelo.ErrMontoInvalido)
	}
	if err := p.Validar(dato); err != nil {
		return Comprobante{}, err
	}
	return Comprobante{
		metodo:     p.Nombre(),
		referencia: strings.ToUpper(strings.TrimSpace(dato)),
		monto:      monto,
		vuelto:     0,
	}, nil
}

// PagoEfectivo acepta pagos en efectivo validando el monto entregado cuando se
// especifica un valor numérico (o "EXACTO" para pago justo).
type PagoEfectivo struct{}

// Nombre identifica este método como EFECTIVO.
func (PagoEfectivo) Nombre() string { return "EFECTIVO" }

// Validar verifica que se envíe "EXACTO" o un monto numérico positivo.
func (PagoEfectivo) Validar(dato string) error {
	texto := strings.ToUpper(strings.TrimSpace(dato))
	if texto == "" || texto == "EXACTO" {
		return nil
	}
	entregado, err := strconv.ParseFloat(texto, 64)
	if err != nil || entregado <= 0 {
		return modelo.NuevoErrorNegocio(
			"pagos",
			"PagoEfectivo.Validar",
			"indique 'EXACTO' o un monto numérico positivo recibido",
			modelo.ErrDatoPagoInvalido,
		)
	}
	return nil
}

// Procesar calcula el vuelto si el cliente entrega más dinero que el total del pedido.
func (p PagoEfectivo) Procesar(monto float64, dato string) (Comprobante, error) {
	if monto <= 0 {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "PagoEfectivo.Procesar", "monto inválido", modelo.ErrMontoInvalido)
	}
	if err := p.Validar(dato); err != nil {
		return Comprobante{}, err
	}

	texto := strings.ToUpper(strings.TrimSpace(dato))
	entregado := monto
	if texto != "" && texto != "EXACTO" {
		var err error
		entregado, err = strconv.ParseFloat(texto, 64)
		if err != nil {
			return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "PagoEfectivo.Procesar", texto, modelo.ErrDatoPagoInvalido)
		}
	}

	// Margen mínimo de 0.005 para evitar falsos rechazos por redondeo binario de float64.
	if entregado+0.005 < monto {
		return Comprobante{}, modelo.NuevoErrorNegocio(
			"pagos",
			"PagoEfectivo.Procesar",
			fmt.Sprintf("entregado $%.2f menor al total $%.2f", entregado, monto),
			modelo.ErrMontoInvalido,
		)
	}

	vuelto := entregado - monto
	if vuelto < 0.005 {
		vuelto = 0
	}
	return Comprobante{
		metodo:     p.Nombre(),
		referencia: fmt.Sprintf("CAJA-$%.2f", entregado),
		monto:      monto,
		vuelto:     vuelto,
	}, nil
}

// ProcesadorPagos encapsula el registro de métodos de pago en un mapa
// (map[string]MetodoPago) para despachar cada cobro en O(1) mediante interfaces.
type ProcesadorPagos struct {
	metodos map[string]MetodoPago
}

// NuevoProcesadorPagos inicializa el procesador con los tres métodos estándar de TiendaFácil.
func NuevoProcesadorPagos() *ProcesadorPagos {
	p := &ProcesadorPagos{
		metodos: make(map[string]MetodoPago),
	}
	_ = p.RegistrarMetodo(PagoTarjeta{})
	_ = p.RegistrarMetodo(PagoTransferencia{})
	_ = p.RegistrarMetodo(PagoEfectivo{})
	return p
}

// RegistrarMetodo añade o reemplaza dinámicamente un método que implemente MetodoPago.
func (p *ProcesadorPagos) RegistrarMetodo(m MetodoPago) error {
	if m == nil || strings.TrimSpace(m.Nombre()) == "" {
		return modelo.NuevoErrorNegocio("pagos", "RegistrarMetodo", "método nulo o sin nombre", modelo.ErrMetodoPagoInvalido)
	}
	clave := strings.ToUpper(strings.TrimSpace(m.Nombre()))
	p.metodos[clave] = m
	return nil
}

// Pagar selecciona polimórficamente el método de pago, procesa el cobro y
// transiciona el pedido a estado PAGADO solo si todo fue exitoso.
func (p *ProcesadorPagos) Pagar(pedido *modelo.Pedido, nombreMetodo, dato string) (Comprobante, error) {
	if pedido == nil {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "Pagar", "pedido nulo", modelo.ErrNumeroPedidoInvalido)
	}
	if pedido.Estado() == modelo.Pagado {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "Pagar", fmt.Sprintf("pedido #%d", pedido.Numero()), modelo.ErrPedidoYaPagado)
	}
	if pedido.Estado() == modelo.Cancelado {
		return Comprobante{}, modelo.NuevoErrorNegocio("pagos", "Pagar", fmt.Sprintf("pedido #%d", pedido.Numero()), modelo.ErrPedidoCancelado)
	}

	clave := strings.ToUpper(strings.TrimSpace(nombreMetodo))
	metodo, existe := p.metodos[clave]
	if !existe {
		return Comprobante{}, modelo.NuevoErrorNegocio(
			"pagos",
			"Pagar",
			fmt.Sprintf("método %q no registrado", nombreMetodo),
			modelo.ErrMetodoPagoInvalido,
		)
	}

	comprobante, err := metodo.Procesar(pedido.Total(), dato)
	if err != nil {
		return Comprobante{}, err
	}

	if err := pedido.MarcarPagado(comprobante.Metodo(), comprobante.Referencia()); err != nil {
		return Comprobante{}, err
	}
	return comprobante, nil
}
