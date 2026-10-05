package actaspdf

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestFormatoMonedaYPlazo(t *testing.T) {
	if got := Moneda(decimal.RequireFromString("1234567.50")); got != "1.234.567,50" {
		t.Fatalf("moneda inesperada: %s", got)
	}
	if got := MonedaLetras(decimal.NewFromInt(10_000_000)); got != "DIEZ MILLONES DE PESOS" {
		t.Fatalf("moneda en letras inesperada: %s", got)
	}
	if got := PlazoLetras(2, 15); got != "dos (2) meses y quince (15) días" {
		t.Fatalf("plazo inesperado: %s", got)
	}
}
