package actaspdf

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/udistrital/novedades_mid/models"
)

type GeneradorCesion struct{}

func monedaCesion(valor decimal.Decimal) string {
	if valor.Equal(decimal.NewFromInt(1)) {
		return "01"
	}
	return strings.ReplaceAll(Moneda(valor), ".", ",")
}

func monedaLetrasCesion(valor decimal.Decimal) string {
	if valor.Equal(decimal.NewFromInt(1)) {
		return "Un Peso"
	}
	return tituloPalabrasSuspension(MonedaLetras(valor))
}

func (GeneradorCesion) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.CesionActa)
	if !ok {
		return nil, fmt.Errorf("payload de cesión inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaCesion, &d.ActaBase, nil)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	agregarPersona(c, "cesionario", &d.Cesionario)
	c["fecha_cesion"] = FechaLetras(d.FechaCesion)
	c["fecha_terminacion_cedente"] = FechaLetras(d.FechaTerminacionCedente)
	c["valor"] = monedaCesion(d.Contrato.ValorContrato)
	c["valor_letras"] = monedaLetrasCesion(d.Contrato.ValorContrato)
	c["valor_desembolsado"] = monedaCesion(d.ValorDesembolsado)
	c["valor_desembolsado_letras"] = monedaLetrasCesion(d.ValorDesembolsado)
	c["valor_a_favor"] = monedaCesion(d.ValorAFavor)
	c["valor_a_favor_letras"] = monedaLetrasCesion(d.ValorAFavor)
	c["valor_cesionario"] = monedaCesion(d.ValorCesionario)
	c["valor_cesionario_letras"] = monedaLetrasCesion(d.ValorCesionario)
	c["plazo"] = strings.ToUpper(c["plazo"])
	c["plazo_cedente_letras"] = strings.ToUpper(EscapeTextoUsuario(d.PlazoCedente))
	c["dias_pago_cedente_letras"] = strings.ToUpper(EscapeTextoUsuario(d.DiasPagoCedente))
	c["plazo_cesionario"] = EscapeTextoUsuario(d.PlazoCesionario)
	c["numero_oficio_supervisor"] = EscapeTextoUsuario(d.NumeroOficioSupervisor)
	c["fecha_oficio_supervisor"] = FechaLetras(d.FechaOficioSupervisor)
	c["numero_solicitud"] = EscapeTextoUsuario(OVacio(d.NumeroSolicitud))
	c["fecha_solicitud"] = FechaLetras(d.FechaSolicitud)
	c["texto_clausula_15"] = TextoClausula15Cesion
	c["resolucion_rectoria_cesion"] = ResolucionRectoriaCesion

	doc.tablaActaTabular([]filaActaTabular{
		{"CONTRATO", c["tipo_contrato"], false, false},
		{"No. CONTRATO", T("{numero_contrato} suscrito el {fecha_suscripcion}", c), false, true},
		{"PLAZO", c["plazo"], true, false},
		{"FECHA DE SUSCRIPCIÓN", c["fecha_suscripcion"], false, false},
		{"FECHA DE INICIO", c["fecha_inicio"], false, false},
		{"ORDENADOR DEL GASTO", T("{ordenador_nombre}, mayor de edad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} Expedida en {ordenador_ciudad}", c), false, false},
		{"SUPERVISOR", T("{supervisor_nombre}, mayor de edad, identificado(a) con {supervisor_tipo_doc} No. {supervisor_documento} Expedida en {supervisor_ciudad}", c), false, false},
		{"CDP", c["cdp_numero"], true, false},
		{"CRP", c["rp_numero"], true, false},
		{"CEDENTE", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} Expedida en {contratista_ciudad}", c), false, false},
		{"CESIONARIO", T("{cesionario_nombre}, mayor de edad, identificado(a) con {cesionario_tipo_doc} No. {cesionario_documento} Expedida en {cesionario_ciudad}", c), false, false},
	})
	const cuerpoX, cuerpoAncho = 26.46, 164.04
	const considerandoX, considerandoAncho = 33.87, 156.63
	const viñetaX, viñetaAncho = 37.63, 152.87
	doc.parrafoActaTabular(T(TextoComparecenciaCesion, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	considerandos := []string{TextoConsiderando1Cesion, TextoConsiderando2Cesion, TextoConsiderando3Cesion, TextoConsiderando4Cesion}
	if d.SuspensionPrevia != nil {
		c["fecha_acta_suspension_previa"] = FechaLetras(d.SuspensionPrevia.FechaActa)
		c["fecha_inicio_suspension"] = FechaLetras(d.SuspensionPrevia.FechaInicioSuspension)
		c["fecha_fin_suspension"] = FechaLetras(d.SuspensionPrevia.FechaFinSuspension)
		considerandos = append(considerandos, "Que, mediante acta con fecha de suscripción del {fecha_acta_suspension_previa}, se suspendió el {tipo_contrato} No. {numero_contrato} de {vigencia} durante el periodo comprendido entre el {fecha_inicio_suspension} y el día {fecha_fin_suspension}.")
	}
	if d.ReinicioPrevio != nil {
		c["fecha_acta_reinicio_previo"] = FechaLetras(d.ReinicioPrevio.FechaActa)
		considerandos = append(considerandos, "Que, mediante acta con fecha de suscripción del {fecha_acta_reinicio_previo}, se reinició el {tipo_contrato} No. {numero_contrato} de {vigencia}.")
	}
	if d.AdicionPrevia != nil {
		a := d.AdicionPrevia
		c["fecha_prorroga"] = FechaLetras(a.Fecha)
		c["valor_adicion"] = monedaCesion(a.ValorAdicion)
		c["valor_adicion_letras"] = monedaLetrasCesion(a.ValorAdicion)
		c["plazo_prorroga_letras"] = PlazoLetras(a.ProrrogaMeses, a.ProrrogaDias)
		c["fecha_oficio_adicion"] = FechaLetrasPtr(a.FechaOficio)
		c["numero_solicitud_adicion"] = EscapeTextoUsuario(OVacio(a.NumeroSolicitud))
		c["fecha_solicitud_adicion"] = FechaLetrasPtr(a.FechaSolicitud)
		considerandos = append(considerandos, "Que el día {fecha_prorroga}, se realizó la modificación en adición y prórroga, al {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden por la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/CTE), y prórroga en tiempo por {plazo_prorroga_letras}, en atención a la solicitud recibida por correo electrónico, de fecha {fecha_oficio_adicion}, por medio de la cual, el {ordenador_rol}, solicitó la citada modificación; cuya justificación se encuentra descrita en la solicitud de necesidad No. {numero_solicitud_adicion} del {fecha_solicitud_adicion}, con respaldo del CDP {cdp_numero} de {cdp_vigencia}.")
	}
	considerandos = append(considerandos, TextoConsiderando5Cesion, TextoConsiderando6Cesion, TextoConsiderando7Cesion)
	if d.NuevoConsiderando != nil && strings.TrimSpace(*d.NuevoConsiderando) != "" {
		considerandos = append(considerandos, EscapeTextoUsuario(*d.NuevoConsiderando))
	}
	for i, texto := range considerandos {
		if i == 4 {
			doc.pdf.AddPage()
			doc.pdf.SetY(doc.formato.Diseno.MargenSuperior)
		}
		doc.parrafoActaTabular(T(texto, c), considerandoX, considerandoAncho, doc.lineHeight, i+1, false)
	}
	for _, texto := range []string{TextoFinanciero1Cesion, TextoFinanciero2Cesion, TextoFinanciero3Cesion} {
		doc.parrafoActaTabular(T(texto, c), viñetaX, viñetaAncho, doc.lineHeight, 0, true)
	}
	doc.parrafoActaTabular("Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>", cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	for _, texto := range []string{TextoClausula1Cesion, TextoClausula2Cesion, TextoClausula3Cesion, TextoClausula4Cesion, TextoClausula5Cesion} {
		doc.parrafoActaTabular(T(texto, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoActaTabular("<b>CLAUSULA SEXTA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	doc.pdf.AddPage()
	doc.pdf.SetY(42.93)
	doc.parrafoActaTabular(T("En constancia de lo consignado en el presente documento, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}.", c), cuerpoX, cuerpoAncho, 0, 0, false)
	doc.firmasCesion(c["ordenador_nombre"], c["supervisor_nombre"], c["contratista_nombre"], c["cesionario_nombre"])
	doc.revisionCesion(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}

//go:embed assets/cesion_sigud.png
var logoSIGUDCesion []byte

func (d *Documento) firmasCesion(ordenador, supervisor, cedente, cesionario string) {
	p := d.pdf
	firmar := func(x, y float64, nombre, rol string) {
		p.SetFont("Roboto", "", 8)
		p.Text(x, y, "______________________________________")
		p.Text(x, y+4.70, nombre)
		p.Text(x, y+9.40, rol)
	}
	firmar(28.22, 62.54, ordenador, "Ordenador del Gasto")
	firmar(126.29, 62.54, supervisor, "Supervisor")
	firmar(28.22, 87.94, cedente, "Cedente")
	firmar(126.29, 87.94, cesionario, "Cesionario")
}

func (d *Documento) revisionCesion(elaboro, aprobo string) {
	p := d.pdf
	x, y := 26.46, 99.05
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
	izquierdas := []float64{x + 1.76, x + anchos[0] + 1.76, x + anchos[0] + anchos[1] + 1.76, x + anchos[0] + anchos[1] + anchos[2] + 1.76}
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
