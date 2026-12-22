package actaspdf

import (
	"context"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/udistrital/novedades_mid/models"
)

type GeneradorTerminacionLiquidacion struct{}

func monedaTerminacion(valor decimal.Decimal) string {
	return strings.ReplaceAll(Moneda(valor), ".", ",")
}

func monedaLetrasTerminacion(valor decimal.Decimal) string {
	if valor.Equal(decimal.NewFromInt(1)) {
		return "UN PESO"
	}
	return strings.ReplaceAll(MonedaLetras(valor), " UNO PESOS", " UN PESOS")
}

func (GeneradorTerminacionLiquidacion) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.TerminacionLiquidacionActa)
	if !ok {
		return nil, fmt.Errorf("payload de terminación y liquidación inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaTerminacionLiquidacion, &d.ActaBase, nil)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	c["fecha_terminacion_anticipada"] = FechaLetras(d.FechaTerminacionAnticipada)
	c["fecha_terminacion_oficio"] = c["fecha_terminacion_anticipada"]
	if d.FechaTerminacionOficio != nil && !d.FechaTerminacionOficio.IsZero() {
		c["fecha_terminacion_oficio"] = FechaLetras(*d.FechaTerminacionOficio)
	}
	c["valor"] = monedaTerminacion(d.Contrato.ValorContrato)
	c["valor_letras"] = monedaLetrasTerminacion(d.Contrato.ValorContrato)
	c["valor_desembolsado"] = monedaTerminacion(d.ValorDesembolsado)
	c["valor_desembolsado_letras"] = monedaLetrasTerminacion(d.ValorDesembolsado)
	c["saldo_contratista"] = monedaTerminacion(d.SaldoContratista)
	c["saldo_contratista_letras"] = monedaLetrasTerminacion(d.SaldoContratista)
	c["saldo_universidad"] = monedaTerminacion(*d.SaldoUniversidad)
	c["saldo_universidad_letras"] = monedaLetrasTerminacion(*d.SaldoUniversidad)
	c["plazo"] = strings.ToUpper(c["plazo"])
	c["fecha_certificacion"] = FechaLetras(d.FechaCertificacion)
	c["numero_oficio_supervisor"] = EscapeTextoUsuario(d.NumeroOficioSupervisor)
	c["fecha_oficio_supervisor"] = FechaLetras(d.FechaOficioSupervisor)
	c["numero_oficio_ordenador"] = EscapeTextoUsuario(d.NumeroOficioOrdenador)
	c["fecha_oficio_ordenador"] = FechaLetras(d.FechaOficioOrdenador)
	c["fecha_efectos_legales"] = FechaLetras(d.FechaEfectosLegales)
	c["texto_clausula_17"] = TextoClausula17Terminacion

	doc.tablaActaTabular([]filaActaTabular{
		{"CONTRATO", c["tipo_contrato"], false, false},
		{"CONTRATO No.", T("{numero_contrato} suscrito el {fecha_suscripcion}", c), false, true},
		{"CONTRATANTE", ContratanteTablaSuspension, false, false},
		{"CONTRATISTA", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} Expedida en {contratista_ciudad}", c), false, false},
		{"SUPERVISOR", T("{supervisor_nombre}, mayor de edad, identificado(a) con {supervisor_tipo_doc} No. {supervisor_documento} Expedida en {supervisor_ciudad}", c), false, false},
		{"PLAZO", c["plazo"], true, false},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c), false, false},
		{"CDP", c["cdp_numero"], true, false},
		{"CRP", c["rp_numero"], true, false},
		{"FECHA DE INICIO", c["fecha_inicio"], false, false},
	})
	const cuerpoX, cuerpoAncho = 26.46, 164.04
	const considerandoX, considerandoAncho = 33.87, 156.63
	const clausulaX, clausulaAncho = 25.65, 164.85
	doc.parrafoActaTabular(T(TextoComparecenciaTerminacion, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	considerandos := []string{
		TextoConsiderando1Terminacion, TextoConsiderando2Terminacion, TextoConsiderando3Terminacion,
		TextoConsiderando4Terminacion, TextoConsiderando5Terminacion, TextoConsiderando6Terminacion,
		TextoConsiderando7Terminacion, TextoConsiderando8Terminacion,
	}
	if d.AdicionPrevia != nil {
		a := d.AdicionPrevia
		c["fecha_prorroga"] = FechaLetras(a.Fecha)
		c["valor_adicion_letras"] = monedaLetrasTerminacion(a.ValorAdicion)
		c["valor_adicion"] = monedaTerminacion(a.ValorAdicion)
		c["plazo_prorroga_letras"] = PlazoLetras(a.ProrrogaMeses, a.ProrrogaDias)
		considerandos = append(considerandos, "Que el día {fecha_prorroga} se realizó la modificación en adición y prórroga al {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden por la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/CTE), y prórroga en tiempo por {plazo_prorroga_letras}.")
	}
	for i, texto := range considerandos {
		if i == 5 {
			doc.pdf.AddPage()
			doc.pdf.SetY(doc.formato.Diseno.MargenSuperior)
		}
		doc.parrafoActaTabular(T(texto, c), considerandoX, considerandoAncho, doc.lineHeight, i+1, false)
	}
	doc.parrafoActaTabular("Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>", cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	doc.parrafoActaTabular(T(TextoClausula1Terminacion, c), clausulaX, clausulaAncho, 0, 0, false)
	doc.cuadroFinancieroTerminacion(c)
	doc.espacioHastaTerminacion(146.85)
	doc.parrafoActaTabular(T(TextoClausula2Terminacion, c), clausulaX, clausulaAncho, doc.lineHeight, 0, false)
	doc.espacioHastaTerminacion(167.54)
	doc.parrafoActaTabular(T(TextoClausula3Terminacion, c), clausulaX, clausulaAncho, doc.lineHeight, 0, false)
	doc.espacioHastaTerminacion(184.00)
	doc.parrafoActaTabular(T(TextoClausula4Terminacion, c), clausulaX, clausulaAncho, doc.lineHeight, 0, false)
	doc.espacioHastaTerminacion(208.95)
	doc.parrafoActaTabular(T(TextoClausula5Terminacion, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoActaTabular("<b>CLÁUSULA SEXTA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	doc.espacioHastaTerminacion(225.40)
	doc.parrafoActaTabular(T("En constancia de lo consignado en el presente documento, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}", c), cuerpoX, cuerpoAncho, 0, 0, false)
	doc.pdf.AddPage()
	doc.firmasTerminacion(c["ordenador_nombre"], c["supervisor_nombre"], c["contratista_nombre"])
	doc.revisionTerminacion(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}

func (d *Documento) espacioHastaTerminacion(y float64) {
	if d.pdf.GetY() < y {
		d.pdf.SetY(y)
	}
}

func (d *Documento) cuadroFinancieroTerminacion(c Contexto) {
	p := d.pdf
	d.espacioHastaTerminacion(122.15)
	y := p.GetY() + 2.72
	filas := [][2]string{
		{"Valor del contrato", "$" + c["valor"]},
		{"Valor desembolsado", "$" + c["valor_desembolsado"]},
		{"Saldo a favor del contratista", "$" + c["saldo_contratista"]},
		{"Saldo a favor de la Universidad", "$" + c["saldo_universidad"]},
	}
	for _, fila := range filas {
		p.SetFont("Roboto", "B", 8)
		p.Text(28.22, y, fila[0])
		p.SetFont("Roboto", "", 8)
		p.Text(126.29, y, fila[1])
		y += 4.70
	}
	p.SetY(y + 3.30)
}

func (d *Documento) firmasTerminacion(ordenador, supervisor, contratista string) {
	p := d.pdf
	firmar := func(x, y float64, nombre, rol string) {
		p.SetFont("Roboto", "", 8)
		p.Text(x, y, "______________________________________")
		p.Text(x, y+4.70, nombre)
		p.Text(x, y+9.40, rol)
	}
	firmar(28.22, 58.08, ordenador, "Ordenador de Gasto")
	firmar(126.29, 58.08, supervisor, "Supervisor")
	firmar(28.22, 82.30, contratista, "Contratista")
}

func (d *Documento) revisionTerminacion(elaboro, aprobo string) {
	p := d.pdf
	x, y := 17.64, 104.84
	anchos := []float64{26.11, 49.04, 49.04, 56.09}
	p.SetFont("Roboto", "", 8)
	lineasElaboro := p.SplitText(strings.TrimSpace(elaboro), anchos[1]-2)
	altoElaboro := 5.07
	if len(lineasElaboro) > 1 {
		altoElaboro += float64(len(lineasElaboro)-1) * 3.31
	}
	lineasAprobacion := p.SplitText(strings.TrimSpace(aprobo), anchos[1]-2)
	altoAprobacion := 5.07
	if len(lineasAprobacion) > 1 {
		altoAprobacion += float64(len(lineasAprobacion)-1) * 3.31
	}
	alto := 5.07 + altoElaboro + altoAprobacion
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.35)
	p.Rect(x, y, 180.28, alto, "D")
	separador := x
	for i := 0; i < 3; i++ {
		separador += anchos[i]
		p.Line(separador, y, separador, y+alto)
	}
	p.Line(x, y+5.07, x+180.28, y+5.07)
	p.Line(x, y+5.07+altoElaboro, x+180.28, y+5.07+altoElaboro)
	izquierdas := []float64{x + 1.88, x + anchos[0] + 1.88, x + anchos[0] + anchos[1] + 1.88, x + anchos[0] + anchos[1] + anchos[2] + 1.88}
	p.SetFont("Roboto", "B", 8)
	for i, cabecera := range []string{"Nombre", "Cargo", "Firma"} {
		p.Text(izquierdas[i+1], y+3.50, cabecera)
	}
	filas := [][]string{{"Proyectó", elaboro, "Abogado Oficina de Contratación"}, {"Aprobó", aprobo, "Jefe Oficina de Contratación"}}
	for i, fila := range filas {
		baseY := y + 8.57
		if i > 0 {
			baseY += altoElaboro
		}
		p.SetFont("Roboto", "B", 8)
		p.Text(izquierdas[0], baseY, fila[0])
		p.SetFont("Roboto", "", 8)
		for j, linea := range p.SplitText(strings.TrimSpace(fila[1]), anchos[1]-2) {
			p.Text(izquierdas[1], baseY+float64(j)*3.31, linea)
		}
		p.Text(izquierdas[2], baseY, fila[2])
	}
}
