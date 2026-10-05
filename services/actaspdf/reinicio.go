package actaspdf

import (
	"context"
	"fmt"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorReinicio struct{}

func (GeneradorReinicio) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.ReinicioActa)
	if !ok {
		return nil, fmt.Errorf("payload de reinicio inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaReinicio, &d.ActaBase, nil)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	c["fecha_acta_suspension"] = FechaLetras(d.SuspensionPrevia.FechaActa)
	c["fecha_inicio_suspension"] = FechaLetras(d.SuspensionPrevia.FechaInicioSuspension)
	c["fecha_fin_suspension"] = FechaLetras(d.SuspensionPrevia.FechaFinSuspension)
	c["fecha_reinicio"] = FechaLetras(*d.FechaReinicio)
	c["texto_paragrafo_19"] = TextoParagrafo19Garantia

	plazo := c["plazo"]
	if d.Contrato.PlazoDias != nil && *d.Contrato.PlazoDias > 0 {
		plazo = fmt.Sprintf("%d Días", *d.Contrato.PlazoDias)
	}
	doc.Titulo("ACTA DE REINICIO")
	doc.InfoTabla([][2]string{
		{"CONTRATO", c["tipo_contrato"]},
		{"No. CONTRATO", T("{numero_contrato}, suscrito el {fecha_suscripcion}", c)},
		{"CONTRATANTE", Universidad},
		{"CONTRATISTA", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}", c)},
		{"OBJETO", c["objeto_contrato"]},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c)},
		{"PLAZO", plazo},
		{"FECHA DE INICIO", c["fecha_inicio"]},
		{"PERIODO SUSPENSIÓN", T("Del día {fecha_inicio_suspension} al {fecha_fin_suspension}", c)},
		{"FECHA DE REINICIO", c["fecha_reinicio"]},
	})
	doc.Parrafo(T("Entre los suscritos, a saber, <b>{supervisor_nombre}</b>, identificado con {supervisor_tipo_doc} No. {supervisor_documento} de {supervisor_ciudad}, en su calidad de {supervisor_rol}, y <b>{contratista_nombre}</b>, identificado con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad}, en su calidad de contratista, se ha determinado <b>REINICIAR</b> el {tipo_contrato} No. {numero_contrato} del año {vigencia}, previas las siguientes consideraciones:", c))
	doc.Considerandos([]string{
		"Que entre la {universidad} y {contratista_nombre}, se suscribió el CPS No. {numero_contrato} del año {vigencia}, cuyo objeto es \"{objeto_contrato}\".",
		"Que mediante acta de fecha {fecha_acta_suspension}, se suspendió el Contrato No. {numero_contrato} del año {vigencia}, durante el periodo comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension} del año {vigencia}.",
		"Que de conformidad con el parágrafo de la cláusula 19 - Suspensión del CPS No. {numero_contrato} del año {vigencia}, la cual establece que: \"{texto_paragrafo_19}\", se hace necesario que el contratista amplíe las garantías requeridas con la suscripción del contrato por el término de duración de la suspensión.",
	}, c)
	doc.Seccion(CierreAcuerdo)
	clauses := AgregarNuevaClausula([]Clausula{
		{Encabezado: "REINICIAR.", Cuerpo: "El Contrato No. {numero_contrato} del año {vigencia} suscrito con {contratista_nombre}, a partir del día {fecha_reinicio}."},
		{Encabezado: "GARANTÍA.", Cuerpo: "<b>EL CONTRATISTA</b> se compromete a modificar la Póliza de Cumplimiento expedida en virtud del {tipo_contrato} No. {numero_contrato} del año {vigencia}, de conformidad con la suscripción del presente documento."},
		{Encabezado: "PUBLICACIÓN.", Cuerpo: "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y en concordancia con la normatividad vigente, se procederá a la publicación del presente documento de reinicio en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."},
	}, d.NuevaClausula)
	doc.Clausulas(clauses, c, 0)
	fecha := d.FechaExpedicionActa
	doc.Parrafo(fmt.Sprintf("Para constancia, firman las partes a los %d días del mes %s del año %d.", fecha.Day(), meses[int(fecha.Month())-1], fecha.Year()))
	doc.Firmas([][2]string{
		{c["supervisor_nombre"], T("C.C. {supervisor_documento} – {supervisor_rol}", c)},
		{c["contratista_nombre"], T("C.C. {contratista_documento} – Contratista", c)},
	})
	doc.Revision(c["elaboro"], "Abogado Oficina de Contratación", c["jefe_juridica_nombre"], "Jefe Oficina de Contratación")
	return doc.Bytes()
}
