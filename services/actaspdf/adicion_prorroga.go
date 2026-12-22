package actaspdf

import (
	"context"
	"fmt"
	"strings"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorAdicionProrroga struct{}

func (GeneradorAdicionProrroga) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.AdicionProrrogaActa)
	if !ok {
		return nil, fmt.Errorf("payload de adición y prórroga inválido")
	}
	if d.TamanoLetra == nil {
		return nil, fmt.Errorf("tamaño de letra no configurado")
	}
	c := ContextoComun(&d.ActaBase)
	prorroga := plazoReferencia(d.ProrrogaMeses, d.ProrrogaDias)
	nuevoPlazo := vacio
	if d.NuevoPlazoContrato != nil && strings.TrimSpace(*d.NuevoPlazoContrato) != "" {
		nuevoPlazo = *d.NuevoPlazoContrato
	}
	c["valor"] = strings.ReplaceAll(c["valor"], ".", ",")
	c["valor_letras"] = strings.ReplaceAll(c["valor_letras"], "Y UNO PESOS", "Y UN PESOS")
	c["valor_adicion"] = strings.ReplaceAll(Moneda(d.ValorAdicion), ".", ",")
	c["valor_adicion_letras"] = MonedaLetras(d.ValorAdicion)
	if d.ValorAdicion.IntPart() == 1 && d.ValorAdicion.Equal(d.ValorAdicion.Truncate(0)) {
		c["valor_adicion_letras"] = "UN PESO"
	}
	c["nuevo_valor_total"] = strings.ReplaceAll(Moneda(d.NuevoValorTotal), ".", ",")
	c["nuevo_valor_total_letras"] = MonedaLetras(d.NuevoValorTotal)
	c["tiempo_prorroga_letras"] = prorroga
	c["nuevo_plazo_contrato"] = EscapeTextoUsuario(nuevoPlazo)
	c["numero_oficio"] = EscapeTextoUsuario(d.NumeroOficio)
	c["fecha_oficio"] = FechaLetras(d.FechaOficio)
	c["numero_solicitud"] = EscapeTextoUsuario(d.NumeroSolicitud)
	c["fecha_solicitud"] = FechaLetras(d.FechaSolicitud)
	c["texto_clausula_16"] = TextoClausula16Prorroga
	c["circular"] = CircularColombiaCompra
	c["limite_adicion"] = fmt.Sprint(LimiteAdicionPorcentaje)
	if d.CesionPrevia != nil {
		c["fecha_cesion"] = FechaLetras(d.CesionPrevia.FechaCesion)
		c["cedente_nombre"] = EscapeTextoUsuario(d.CesionPrevia.CedenteNombre)
	}

	formato := Formatos[string(models.TipoActaAdicionProrroga)]
	formato.Titulo = strings.ToUpper(T("MODIFICACIÓN: PRÓRROGA Y ADICIÓN No. 1 AL {tipo_contrato} No. {numero_contrato} DE {vigencia} CELEBRADO ENTRE LA UNIVERSIDAD DISTRITAL FRANCISCO JOSÉ DE CALDAS Y {contratista_nombre}", c))
	formato.Titulo = strings.ReplaceAll(formato.Titulo, "NO.", "No.")
	formato.Cabecera = strings.ReplaceAll(formato.Titulo, "PROFESIONALES O APOYO", "PROFESIONALES O\nAPOYO")
	formato.Cabecera = strings.ReplaceAll(formato.Cabecera, "JOSÉ DE CALDAS Y", "JOSÉ DE\nCALDAS Y")
	pie := append([]string{"_______________________________________________________________________________________"}, PieOficinaContratacion...)
	doc, err := NuevoDocumento(ctx, formato, *d.TamanoLetra, pie)
	if err != nil {
		return nil, err
	}
	doc.parrafoReferencia(T("Entre los suscritos, de una parte, <b>{ordenador_nombre},</b> mayor de edad, vecino(a) de esta ciudad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} expedida en {ordenador_ciudad}, quien actúa en calidad de {ordenador_rol}, según {ordenador_resolucion} , debidamente autorizado para contratar, según Acuerdo No. 003 de 2015 del Consejo Superior Universitario, quien en lo sucesivo se denominará <b>LA UNIVERSIDAD,</b> con <b>NIT {nit},</b> ente universitario autónomo, de conformidad con la Ley 30 de 1992, y, de otra, <b>{contratista_nombre},</b> identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}, y quien para los efectos del presente documento, se denominará <b>EL CONTRATISTA,</b> acordamos del {tipo_contrato} No. {numero_contrato} de {vigencia}, teniendo en cuenta los siguientes documentos y consideraciones:", c), 0, doc.lineHeight)
	considerations := []string{
		"El día {fecha_suscripcion}, <b>LA UNIVERSIDAD y EL CONTRATISTA</b> suscribieron el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es <b>\"{objeto_contrato}\"</b>",
		"Que el plazo de ejecución del contrato se estableció por <b>{plazo}</b> contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}.",
		"Que se pactó como valor del citado contrato, la suma de <b>{valor_letras} MONEDA CORRIENTE (${valor} M/ Cte.)</b>",
		"Que la <b>CLÁUSULA DIECISEIS</b> del {tipo_contrato} No. {numero_contrato} de {vigencia} , establece que: <i>\"{texto_clausula_16}\".</i>",
		"Que mediante oficio {numero_oficio} recibido por la Oficina de Contratación el día {fecha_oficio}, el {ordenador_rol} , solicitó la adición y/ o prorroga del {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden, por un valor de <b>{valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/ Cte.),</b> y prórroga de <b>{tiempo_prorroga_letras},</b> cuya justificación se encuentra descrita en la Solicitud de Necesidad No. {numero_solicitud} del día {fecha_solicitud}.",
		TextoConsiderando6Prorroga,
		"Que quienes suscriben el presente documento son plenamente capaces para hacerlo y obligarse, además de que la Oficina de Contratación de <b>LA UNIVERSIDAD</b> verificó la ausencia de antecedentes disciplinarios, judiciales y fiscales.",
		"Que se cuenta con disponibilidad presupuestal para atender la presente adición, como se desprende del <b>Certificado de Disponibilidad Presupuestal No. {cdp_numero} de {cdp_vigencia},</b> expedido por la Unidad de Presupuesto.",
		TextoConsiderando9Prorroga,
	}
	if d.CesionPrevia != nil {
		considerations = append(considerations, "Que, mediante Acta de Cesión con efectos legales a partir del día {fecha_cesion}, el(la) contratista {cedente_nombre} cede el {tipo_contrato} No. {numero_contrato} de {vigencia}, en todas las obligaciones, términos y condiciones pactadas, a {contratista_nombre}.")
	}
	for i, considerando := range considerations {
		doc.parrafoReferencia(T(considerando, c), i+1, doc.lineHeight)
	}
	doc.Espacio(doc.lineHeight)
	doc.parrafoReferencia("En consecuencia de lo anterior, las partes acuerdan:", 0, 2*doc.lineHeight)
	clausulas := []struct{ titulo, cuerpo, cita string }{
		{"CLÁUSULA PRIMERA.- ADICIONAR", "al valor del {tipo_contrato} No. {numero_contrato} de {vigencia}, la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/Cte.).", ""},
		{"CLÁUSULA SEGUNDA.-", "Como consecuencia de lo anterior, <b>MODIFICAR LA CLAUSULA TERCERA</b> del citado contrato, la cual quedará así:", "“...El valor del presente contrato corresponde a la suma de {nuevo_valor_total_letras} MONEDA CORRIENTE (${nuevo_valor_total} M/ Cte.) , incluido IVA, así como todos los impuestos y retenciones legamente establecidos…”."},
		{"CLÁUSULA TERCERA.- PRORROGAR", "el plazo de ejecución del {tipo_contrato} No. {numero_contrato} de {vigencia} en {tiempo_prorroga_letras}.", ""},
		{"CLÁUSULA CUARTA:", "Como consecuencia de lo anterior, <b>MODIFICAR la CLAUSULA SEXTA</b> del citado contrato, la cual quedará así:", "“...El plazo de ejecución del contrato será de {nuevo_plazo_contrato}, contados a partir de los requisitos de ejecución…”."},
		{"CLÁUSULA QUINTA:", "Las cláusulas y condiciones no modificadas por el presente instrumento continúan vigentes en los términos del contrato primigenio.", ""},
		{"CLÁUSULA SEXTA:", TextoClausula6Prorroga, ""},
		{"CLÁUSULA SÉPTIMA:", TextoClausula7Prorroga, ""},
	}
	for _, clausula := range clausulas {
		doc.parrafoReferencia(T("<b>"+clausula.titulo+"</b> "+clausula.cuerpo, c), 0, doc.lineHeight)
		if clausula.cita != "" {
			doc.parrafoReferencia(T("<i>"+clausula.cita+"</i>", c), 0, doc.lineHeight)
		}
	}
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoReferencia("<b>CLÁUSULA OCTAVA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), 0, doc.lineHeight)
	}
	doc.parrafoReferencia(T("En constancia de lo consignado en el presente documento, se firma en Bogotá D.C., el día {fecha_expedicion_acta}.", c), 0, 0)
	doc.firmasReferencia(c["ordenador_nombre"], c["ordenador_rol"], c["contratista_nombre"])
	doc.revisionReferencia(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}
