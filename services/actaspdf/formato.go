package actaspdf

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/udistrital/novedades_mid/models"
)

const vacio = "________"

var meses = []string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

func FechaLetras(fecha models.FechaActa) string {
	if fecha.IsZero() {
		return vacio
	}
	return fmt.Sprintf("%d de %s de %d", fecha.Day(), meses[int(fecha.Month())-1], fecha.Year())
}

func FechaLetrasPtr(fecha *models.FechaActa) string {
	if fecha == nil {
		return vacio
	}
	return FechaLetras(*fecha)
}

func OVacio(value interface{}) string {
	if value == nil {
		return vacio
	}
	var text string
	switch typed := value.(type) {
	case string:
		text = typed
	case *string:
		if typed == nil {
			return vacio
		}
		text = *typed
	case *int:
		if typed == nil {
			return vacio
		}
		text = strconv.Itoa(*typed)
	default:
		text = fmt.Sprint(value)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return vacio
	}
	return text
}

func Moneda(value decimal.Decimal) string {
	value = value.Round(2)
	parts := strings.Split(value.Abs().StringFixed(2), ".")
	integer := parts[0]
	var groups []string
	for len(integer) > 3 {
		groups = append([]string{integer[len(integer)-3:]}, groups...)
		integer = integer[:len(integer)-3]
	}
	groups = append([]string{integer}, groups...)
	result := strings.Join(groups, ".")
	if value.IsNegative() {
		result = "-" + result
	}
	if len(parts) == 2 && parts[1] != "00" {
		result += "," + parts[1]
	}
	return result
}

func MonedaLetras(value decimal.Decimal) string {
	rounded := value.Round(2)
	integer := rounded.Truncate(0).IntPart()
	words := numeroEspanol(integer)
	connector := " "
	lower := strings.ToLower(words)
	if strings.HasSuffix(lower, "millón") || strings.HasSuffix(lower, "millones") ||
		strings.HasSuffix(lower, "billón") || strings.HasSuffix(lower, "billones") {
		connector = " DE "
	}
	result := strings.ToUpper(words) + connector + "PESOS"
	cents := rounded.Sub(decimal.NewFromInt(integer)).Abs().Mul(decimal.NewFromInt(100)).IntPart()
	if cents > 0 {
		result += " CON " + strings.ToUpper(numeroEspanol(cents)) + " CENTAVOS"
	}
	return result
}

func NumeroLetras(value int) string {
	return fmt.Sprintf("%s (%d)", numeroEspanol(int64(value)), value)
}

func PlazoLetras(months, days int) string {
	parts := make([]string, 0, 2)
	if months > 0 {
		unit := "meses"
		if months == 1 {
			unit = "mes"
		}
		parts = append(parts, NumeroLetras(months)+" "+unit)
	}
	if days > 0 {
		unit := "días"
		if days == 1 {
			unit = "día"
		}
		parts = append(parts, NumeroLetras(days)+" "+unit)
	}
	if len(parts) == 0 {
		return vacio
	}
	return strings.Join(parts, " y ")
}

func numeroEspanol(value int64) string {
	if value < 0 {
		return "menos " + numeroEspanol(-value)
	}
	if value == 0 {
		return "cero"
	}
	if value < 1000 {
		return menorMil(value)
	}
	if value < 1_000_000 {
		thousands := value / 1000
		prefix := "mil"
		if thousands > 1 {
			prefix = apocopar(menorMil(thousands)) + " mil"
		}
		return joinNumero(prefix, value%1000)
	}
	if value < 1_000_000_000_000 {
		millions := value / 1_000_000
		prefix := "un millón"
		if millions > 1 {
			prefix = numeroEspanol(millions) + " millones"
		}
		return joinEscala(prefix, value%1_000_000)
	}
	billions := value / 1_000_000_000_000
	prefix := "un billón"
	if billions > 1 {
		prefix = numeroEspanol(billions) + " billones"
	}
	return joinEscala(prefix, value%1_000_000_000_000)
}

func joinNumero(prefix string, rest int64) string {
	if rest == 0 {
		return prefix
	}
	return prefix + " " + menorMil(rest)
}

func joinEscala(prefix string, rest int64) string {
	if rest == 0 {
		return prefix
	}
	return prefix + " " + numeroEspanol(rest)
}

func apocopar(value string) string {
	value = strings.TrimSuffix(value, "veintiuno") + strings.Repeat("veintiún", boolInt(strings.HasSuffix(value, "veintiuno")))
	if strings.HasSuffix(value, " y uno") {
		value = strings.TrimSuffix(value, " y uno") + " y un"
	} else if strings.HasSuffix(value, "uno") {
		value = strings.TrimSuffix(value, "uno") + "un"
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func menorMil(value int64) string {
	units := []string{"", "uno", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve", "diez", "once", "doce", "trece", "catorce", "quince", "dieciséis", "diecisiete", "dieciocho", "diecinueve", "veinte", "veintiuno", "veintidós", "veintitrés", "veinticuatro", "veinticinco", "veintiséis", "veintisiete", "veintiocho", "veintinueve"}
	if value < 30 {
		return units[value]
	}
	if value < 100 {
		tens := []string{"", "", "", "treinta", "cuarenta", "cincuenta", "sesenta", "setenta", "ochenta", "noventa"}
		result := tens[value/10]
		if value%10 != 0 {
			result += " y " + units[value%10]
		}
		return result
	}
	if value == 100 {
		return "cien"
	}
	hundreds := []string{"", "ciento", "doscientos", "trescientos", "cuatrocientos", "quinientos", "seiscientos", "setecientos", "ochocientos", "novecientos"}
	result := hundreds[value/100]
	if value%100 != 0 {
		result += " " + menorMil(value%100)
	}
	return result
}
