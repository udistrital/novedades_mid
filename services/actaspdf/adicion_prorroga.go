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
	doc, err := DocumentoPara(ctx, models.TipoActaAdicionProrroga, &d.ActaBase, PieOficinaContratacion)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	prorroga := PlazoLetras(d.ProrrogaMeses, d.ProrrogaDias)
	nuevoPlazo := d.Contrato.Plazo + " más " + prorroga
	if d.NuevoPlazoContrato != nil && strings.TrimSpace(*d.NuevoPlazoContrato) != "" {
		nuevoPlazo = *d.NuevoPlazoContrato
	}
	c["valor_adicion"] = Moneda(d.ValorAdicion)
	c["valor_adicion_letras"] = MonedaLetras(d.ValorAdicion)
	c["nuevo_valor_total"] = Moneda(d.NuevoValorTotal)
	c["nuevo_valor_total_letras"] = MonedaLetras(d.NuevoValorTotal)
	c["tiempo_prorroga_letras"] = prorroga
	c["nuevo_plazo_contrato"] = EscapeTextoUsuario(nuevoPlazo)
	c["numero_oficio"] = EscapeTextoUsuario(d.NumeroOficio)
	c["fecha_oficio"] = FechaLetras(d.FechaOficio)
	c["numero_solicitud"] = EscapeTextoUsuario(d.NumeroSolicitud)
	c["fecha_solicitud"] = FechaLetras(d.FechaSolicitud)
	c["texto_clausula_16"] = TextoClausula16Modificacion
	c["circular"] = CircularColombiaCompra
	c["limite_adicion"] = fmt.Sprint(LimiteAdicionPorcentaje)
	if d.CesionPrevia != nil {
		c["fecha_cesion"] = FechaLetras(d.CesionPrevia.FechaCesion)
		c["cedente_nombre"] = EscapeTextoUsuario(d.CesionPrevia.CedenteNombre)
	}

	doc.Titulo(strings.ToUpper(T("MODIFICACIÓN: PRÓRROGA Y ADICIÓN No. 1 AL {tipo_contrato} No. {numero_contrato} DE {vigencia} CELEBRADO ENTRE LA UNIVERSIDAD DISTRITAL FRANCISCO JOSÉ DE CALDAS Y {contratista_nombre}", c)))
	doc.Parrafo(T("Entre los suscritos, de una parte, <b>{ordenador_nombre}</b>, mayor de edad, vecino(a) de esta ciudad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} expedida en {ordenador_ciudad}, quien actúa en calidad de {ordenador_rol}, según {ordenador_resolucion}, debidamente autorizado para contratar, según Acuerdo No. 003 de 2015 del Consejo Superior Universitario, quien en lo sucesivo se denominará <b>LA UNIVERSIDAD</b>, con NIT {nit}, ente universitario autónomo, de conformidad con la Ley 30 de 1992, y, de otra, <b>{contratista_nombre}</b>, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}, y quien para los efectos del presente documento, se denominará <b>EL CONTRATISTA</b>, acordamos <b>prorrogar el plazo y adicionar el valor</b> del {tipo_contrato} No. {numero_contrato} de {vigencia}, teniendo en cuenta los siguientes documentos y consideraciones:", c))
	considerations := []string{
		"El día {fecha_suscripcion}, LA UNIVERSIDAD y EL CONTRATISTA suscribieron el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es \"{objeto_contrato}\".",
		"Que el plazo de ejecución del contrato se estableció por {plazo}, contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}.",
		"Que se pactó como valor del citado contrato, la suma de {valor_letras} MONEDA CORRIENTE (${valor} M/Cte.).",
		"Que la CLÁUSULA DIECISEIS del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece que: \"{texto_clausula_16}\".",
		"Que mediante oficio {numero_oficio} recibido por la Oficina de Contratación el día {fecha_oficio}, el {ordenador_rol}, solicitó la adición y prórroga del {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden, por un valor de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/Cte.), y prórroga de {tiempo_prorroga_letras}, cuya justificación se encuentra descrita en la Solicitud de Necesidad No. {numero_solicitud} del día {fecha_solicitud}.",
		"Que la presente adición no supera el {limite_adicion}% del valor inicialmente pactado, por lo que la solicitud se ajusta a lo consagrado en el inciso 2º del artículo 86 de la Resolución de Rectoría 262 de 2015 (Procedimiento para Adición, Prórroga o Modificación del Contrato), resultando procedente suscribir el presente documento.",
		"Que quienes suscriben el presente documento son plenamente capaces para hacerlo y obligarse, además de que la Oficina de Contratación de LA UNIVERSIDAD verificó la ausencia de antecedentes disciplinarios, judiciales y fiscales.",
		"Que se cuenta con disponibilidad presupuestal para atender la presente adición, como se desprende del Certificado de Disponibilidad Presupuestal No. {cdp_numero} de {cdp_vigencia}, expedido por la Unidad de Presupuesto.",
		"Que el acto aquí planteado es jurídicamente viable, de acuerdo con lo establecido en las normas civiles y comerciales pertinentes, y, en especial, en el Estatuto de Contratación de la Universidad Distrital Francisco José de Caldas y demás normas reglamentarias pertinentes y vigentes.",
	}
	if d.CesionPrevia != nil {
		considerations = append(considerations, "Que, mediante Acta de Cesión con efectos legales a partir del día {fecha_cesion}, el(la) contratista {cedente_nombre} cede el {tipo_contrato} No. {numero_contrato} de {vigencia}, en todas las obligaciones, términos y condiciones pactadas, a {contratista_nombre}.")
	}
	doc.Considerandos(considerations, c)
	doc.Seccion("En consecuencia de lo anterior, las partes acuerdan:")
	clauses := AgregarNuevaClausula([]Clausula{
		{Encabezado: "ADICIONAR", Cuerpo: "al valor del {tipo_contrato} No. {numero_contrato} de {vigencia}, la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/Cte.)."},
		{Cuerpo: "Como consecuencia de lo anterior, MODIFICAR LA CLAUSULA TERCERA del citado contrato, la cual quedará así: \"...El valor del presente contrato corresponde a la suma de {nuevo_valor_total_letras} MONEDA CORRIENTE (${nuevo_valor_total} M/Cte.), incluido IVA, así como todos los impuestos y retenciones legalmente establecidos…\"."},
		{Encabezado: "PRORROGAR", Cuerpo: "el plazo de ejecución del {tipo_contrato} No. {numero_contrato} de {vigencia} en {tiempo_prorroga_letras}."},
		{Cuerpo: "Como consecuencia de lo anterior, MODIFICAR la CLAUSULA SEXTA del citado contrato, la cual quedará así: \"...El plazo de ejecución del contrato será de {nuevo_plazo_contrato}, contados a partir de los requisitos de ejecución…\"."},
		{Cuerpo: "Las cláusulas y condiciones no modificadas por el presente instrumento continúan vigentes en los términos del contrato primigenio."},
		{Cuerpo: "La presente adición y prórroga requiere para su perfeccionamiento y legalización, la suscripción de la misma por las partes, la actualización y aprobación de la garantía única y la expedición del Registro Presupuestal."},
		{Cuerpo: "De conformidad con lo establecido en la {circular}, proferida por Colombia Compra Eficiente, y en atención a lo establecido en el {acuerdo} -Estatuto de Contratación de la Universidad Distrital- la presente Adición y Prórroga se deberá publicar en el portal SECOP II, una vez esté suscrita por las partes, y sea devuelta a la Oficina de Contratación para el archivo correspondiente."},
	}, d.NuevaClausula)
	doc.Clausulas(clauses, c, 0)
	doc.Parrafo(T("En constancia de lo consignado en el presente documento, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}.", c))
	doc.Firmas([][2]string{
		{c["ordenador_nombre"], T("{ordenador_rol} – LA UNIVERSIDAD", c)},
		{c["contratista_nombre"], "EL CONTRATISTA"},
	})
	doc.AgregarRevision(&d.ActaBase, c)
	return doc.Bytes()
}
