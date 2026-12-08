package usuarios

import (
	"errors"
	"testing"
	"tiendafacil/errores"
)

func TestRegistrar(t *testing.T) {
	c, err := Registrar("2200000001", "Jostin", "jostin@ejemplo.com")
	if err != nil || c.Nombre() != "Jostin" {
		t.Fatalf("registro válido: %v", err)
	}
	if _, err := Registrar("99", "Jostin", "jostin@ejemplo.com"); !errors.Is(err, errores.ErrCedulaInvalida) {
		t.Errorf("cédula corta: llegó %v", err)
	}
	if _, err := Registrar("2200000001", "Jostin", "sin-arroba.com"); !errors.Is(err, errores.ErrCorreoInvalido) {
		t.Errorf("correo inválido: llegó %v", err)
	}
	if _, err := Registrar("2200000001", "", "jostin@ejemplo.com"); !errors.Is(err, errores.ErrNombreVacio) {
		t.Errorf("nombre vacío: llegó %v", err)
	}
}
