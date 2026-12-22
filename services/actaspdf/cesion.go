package actaspdf

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"unicode"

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

	doc.tablaCesion([]filaCesion{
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
	doc.parrafoCesion(T(TextoComparecenciaCesion, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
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
		doc.parrafoCesion(T(texto, c), considerandoX, considerandoAncho, doc.lineHeight, i+1, false)
	}
	for _, texto := range []string{TextoFinanciero1Cesion, TextoFinanciero2Cesion, TextoFinanciero3Cesion} {
		doc.parrafoCesion(T(texto, c), viñetaX, viñetaAncho, doc.lineHeight, 0, true)
	}
	doc.parrafoCesion("Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>", cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	for _, texto := range []string{TextoClausula1Cesion, TextoClausula2Cesion, TextoClausula3Cesion, TextoClausula4Cesion, TextoClausula5Cesion} {
		doc.parrafoCesion(T(texto, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoCesion("<b>CLAUSULA SEXTA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	doc.pdf.AddPage()
	doc.pdf.SetY(42.93)
	doc.parrafoCesion(T("En constancia de lo consignado en el presente documento, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}.", c), cuerpoX, cuerpoAncho, 0, 0, false)
	doc.firmasCesion(c["ordenador_nombre"], c["supervisor_nombre"], c["contratista_nombre"], c["cesionario_nombre"])
	doc.revisionCesion(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}

//go:embed assets/cesion_sigud.png
var logoSIGUDCesion []byte

type filaCesion struct {
	rotulo          string
	valor           string
	resaltarValor   bool
	numeroDestacado bool
}

type palabraCesion struct {
	palabraEstilizada
	pegada bool
}

func (d *Documento) tablaCesion(filas []filaCesion) {
	p := d.pdf
	x, y := 28.22, 38.98
	const anchoRotulo, anchoValor = 45.51, 113.59
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.35)
	for i, fila := range filas {
		p.SetFont("Roboto", "", 8)
		lineas := p.SplitText(fila.valor, anchoValor-4.2)
		if len(lineas) == 0 {
			lineas = []string{""}
		}
		alto := 5.07 + float64(len(lineas)-1)*3.31
		if i%2 == 1 {
			p.SetFillColor(212, 212, 212)
			p.Rect(x, y, anchoRotulo+anchoValor, alto, "F")
		}
		p.Rect(x, y, anchoRotulo+anchoValor, alto, "D")
		p.Line(x+anchoRotulo, y, x+anchoRotulo, y+alto)
		p.SetFont("Roboto", "B", 8)
		p.Text(x+3.53, y+3.50, fila.rotulo)
		estilo := ""
		if fila.resaltarValor {
			estilo = "B"
		}
		p.SetFont("Roboto", estilo, 8)
		for j, linea := range lineas {
			xTexto, yTexto := x+anchoRotulo+3.53, y+3.50+float64(j)*3.31
			if fila.numeroDestacado && j == 0 {
				numero, resto, ok := strings.Cut(linea, " ")
				if ok {
					p.SetFont("Roboto", "B", 8)
					p.Text(xTexto, yTexto, numero)
					xTexto += p.GetStringWidth(numero)
					p.SetFont("Roboto", "", 8)
					p.Text(xTexto, yTexto, " "+resto)
					continue
				}
			}
			imprimirLineaCeldaSuspension(p, linea, xTexto, yTexto, anchoValor-5.87, j < len(lineas)-1)
		}
		y += alto
	}
	p.SetY(y + 8.25)
}

func estiloCesion(negrita, cursiva int) string {
	if cursiva > 0 {
		// La referencia usa MediumItalic para los fragmentos simultáneos.
		// Se usa Italic hasta disponer del TTF de ese peso.
		return "I"
	}
	if negrita > 0 {
		return "B"
	}
	return ""
}

// parrafoCesion compone líneas justificadas y conserva los estilos por tramo.
func (d *Documento) parrafoCesion(texto string, x, ancho, espacio float64, numero int, viñeta bool) {
	p := d.pdf
	p.SetCellMargin(0)
	palabras := make([]palabraCesion, 0)
	negrita, cursiva, ultima := 0, 0, 0
	espacioPendiente := true
	agregar := func(fragmento string) {
		estilo := estiloCesion(negrita, cursiva)
		p.SetFont("Roboto", estilo, d.fontSize)
		for i, palabra := range strings.Fields(fragmento) {
			pegada := i == 0 && len(palabras) > 0 && !espacioPendiente && !unicode.IsSpace([]rune(fragmento)[0])
			palabras = append(palabras, palabraCesion{palabraEstilizada{palabra, estilo, p.GetStringWidth(palabra)}, pegada})
		}
		if fragmento != "" {
			runas := []rune(fragmento)
			espacioPendiente = unicode.IsSpace(runas[len(runas)-1])
		}
	}
	for _, pos := range etiquetaEstilo.FindAllStringIndex(texto, -1) {
		agregar(texto[ultima:pos[0]])
		switch strings.ToLower(texto[pos[0]:pos[1]]) {
		case "<b>":
			negrita++
		case "</b>":
			negrita--
		case "<i>":
			cursiva++
		case "</i>":
			cursiva--
		}
		ultima = pos[1]
	}
	agregar(texto[ultima:])
	p.SetFont("Roboto", "", d.fontSize)
	espacioNormal := p.GetStringWidth(" ")
	lineas := make([][]palabraCesion, 0)
	linea := make([]palabraCesion, 0)
	ocupado := 0.0
	for _, palabra := range palabras {
		adicional := palabra.ancho
		if len(linea) > 0 && !palabra.pegada {
			adicional += espacioNormal
		}
		if ocupado+adicional > ancho && len(linea) > 0 {
			if palabra.pegada && len(linea) > 1 {
				anterior := linea[len(linea)-1]
				linea = linea[:len(linea)-1]
				lineas = append(lineas, linea)
				anterior.pegada = false
				linea = []palabraCesion{anterior}
				ocupado = anterior.ancho
			} else {
				lineas = append(lineas, linea)
				linea = nil
				ocupado = 0
				adicional = palabra.ancho
			}
		}
		linea = append(linea, palabra)
		ocupado += adicional
	}
	if len(linea) > 0 {
		lineas = append(lineas, linea)
	}
	for indice, linea := range lineas {
		if p.GetY()+d.lineHeight > pageHeight-d.formato.Diseno.MargenInferior {
			p.AddPage()
		}
		y := p.GetY()
		if indice == 0 {
			p.SetFont("Roboto", "", d.fontSize)
			if numero > 0 {
				p.Text(30.10, y+d.formato.Diseno.BaseTexto, fmt.Sprintf("%d.", numero))
			} else if viñeta {
				p.Text(34.36, y+d.formato.Diseno.BaseTexto, "•")
			}
		}
		anchoTexto := 0.0
		espacios := 0
		for _, palabra := range linea {
			anchoTexto += palabra.ancho
		}
		for i := 1; i < len(linea); i++ {
			if !linea[i].pegada {
				espacios++
			}
		}
		separacion := espacioNormal
		if indice < len(lineas)-1 && espacios > 0 {
			separacion = (ancho - anchoTexto) / float64(espacios)
		}
		posicion := x
		for i, palabra := range linea {
			if i > 0 && !palabra.pegada {
				posicion += separacion
			}
			p.SetFont("Roboto", palabra.estilo, d.fontSize)
			p.Text(posicion, y+d.formato.Diseno.BaseTexto, palabra.texto)
			posicion += palabra.ancho
		}
		p.SetY(y + d.lineHeight)
	}
	p.SetY(p.GetY() + espacio)
}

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
