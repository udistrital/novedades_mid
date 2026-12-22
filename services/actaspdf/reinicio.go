package actaspdf

import (
	"context"
	"fmt"
	"strings"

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
	c["dia_reinicio"] = fmt.Sprint(d.FechaReinicio.Day())
	c["mes_reinicio"] = meses[int(d.FechaReinicio.Month())-1]
	c["anio_reinicio"] = fmt.Sprint(d.FechaReinicio.Year())
	c["valor"] = strings.ReplaceAll(Moneda(d.Contrato.ValorContrato), ".", ",")
	c["valor_letras"] = tituloPalabrasSuspension(MonedaLetras(d.Contrato.ValorContrato))
	plazo := c["plazo"]
	if d.Contrato.PlazoDias != nil && *d.Contrato.PlazoDias > 0 {
		plazo = fmt.Sprintf("%d Días", *d.Contrato.PlazoDias)
	}
	doc.tablaActaTabular([]filaActaTabular{
		{"CONTRATO", c["tipo_contrato"], false, false},
		{"No. CONTRATO", T("{numero_contrato} suscrito el {fecha_suscripcion}", c), false, true},
		{"CONTRATANTE", ContratanteTablaSuspension, false, false},
		{"CONTRATISTA", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} Expedida en {contratista_ciudad}", c), false, false},
		{"OBJETO", c["objeto_contrato"], false, false},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c), false, false},
		{"PLAZO", plazo, true, false},
		{"FECHA DE INICIO", c["fecha_inicio"], false, false},
		{"PERIODO SUSPENSIÓN", T("Del día {fecha_inicio_suspension} al {fecha_fin_suspension}", c), false, false},
		{"FECHA DE REINICIO", c["fecha_reinicio"], false, false},
	})
	const cuerpoX, cuerpoAncho = 26.46, 164.04
	const considerandoX, considerandoAncho = 30.34, 160.16
	doc.parrafoActaTabular(T(TextoComparecenciaReinicio, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	for i, texto := range []string{TextoConsiderando1Reinicio, TextoConsiderando2Reinicio, TextoConsiderando3Reinicio} {
		espacio := 0.0
		if i == 2 {
			espacio = doc.lineHeight
		}
		doc.parrafoActaTabular(T(texto, c), considerandoX, considerandoAncho, espacio, i+1, false)
	}
	doc.parrafoActaTabular(TextoAcuerdoReinicio, cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	for _, texto := range []string{TextoClausula1Reinicio, TextoClausula2Reinicio} {
		doc.parrafoActaTabular(T(texto, c), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	primera, resto, _ := strings.Cut(T(TextoClausula3Reinicio, c), " – ")
	doc.parrafoActaTabularConUltimaJustificada(primera+" –", cuerpoX, cuerpoAncho, 0, 0, false, true)
	doc.parrafoActaTabular(resto, cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoActaTabular("<b>CLÁUSULA CUARTA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), cuerpoX, cuerpoAncho, doc.lineHeight, 0, false)
	}
	doc.pdf.AddPage()
	doc.pdf.SetY(38.70)
	doc.parrafoActaTabular(T("Para constancia, firman las partes a los {dia_reinicio} días del mes {mes_reinicio} del año {anio_reinicio}.", c), cuerpoX, cuerpoAncho, 0, 0, false)
	doc.firmasReinicio(c)
	doc.revisionReinicio(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}

func (d *Documento) firmasReinicio(c Contexto) {
	p := d.pdf
	firmar := func(x float64, nombre, documento, rol string) {
		p.SetFont("Roboto", "", 8)
		p.Text(x, 66.74, "______________________________________")
		p.SetFont("Roboto", "B", 8)
		p.Text(x, 71.44, nombre)
		p.SetFont("Roboto", "", 8)
		p.Text(x, 76.38, "CC. "+documento)
		p.SetFont("Roboto", "B", 8)
		p.Text(x, 81.08, rol)
	}
	firmar(28.22, c["supervisor_nombre"], c["supervisor_documento"], c["supervisor_rol"])
	firmar(126.29, c["contratista_nombre"], c["contratista_documento"], "Contratista")
}

func (d *Documento) revisionReinicio(elaboro, aprobo string) {
	p := d.pdf
	const x, y, ancho = 17.64, 88.79, 180.27
	anchos := [4]float64{26.11, 49.04, 49.04, 56.08}
	p.SetFont("Roboto", "", 8)
	lineas := func(texto string) []string { return p.SplitText(strings.TrimSpace(texto), anchos[1]-2) }
	filas := [2][3]string{{"Elaboró", elaboro, "Abogado Oficina de Contratación"}, {"Revisó y Aprobó", aprobo, "Jefe Oficina de Contratación"}}
	altos := [3]float64{5.07, 5.07, 8.38}
	for i, fila := range filas {
		if n := len(lineas(fila[1])); n > 1 {
			necesario := 5.07 + float64(n-1)*3.31
			if necesario > altos[i+1] {
				altos[i+1] = necesario
			}
		}
	}
	alto := altos[0] + altos[1] + altos[2]
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.35)
	p.Rect(x, y, ancho, alto, "D")
	izquierdas := [4]float64{x + 1.76, x + anchos[0] + 1.76, x + anchos[0] + anchos[1] + 1.76, x + anchos[0] + anchos[1] + anchos[2] + 1.76}
	separador := x
	for i := 0; i < 3; i++ {
		separador += anchos[i]
		p.Line(separador, y, separador, y+alto)
	}
	p.Line(x, y+altos[0], x+ancho, y+altos[0])
	p.Line(x, y+altos[0]+altos[1], x+ancho, y+altos[0]+altos[1])
	p.SetFont("Roboto", "B", 8)
	for i, texto := range []string{"Funcionario", "Nombre", "Cargo", "Firma"} {
		p.Text(izquierdas[i], y+3.50, texto)
	}
	for i, fila := range filas {
		baseY := y + altos[0] + 3.50
		if i == 1 {
			baseY += altos[1]
		}
		p.SetFont("Roboto", "B", 8)
		p.Text(izquierdas[0], baseY, fila[0])
		p.SetFont("Roboto", "", 8)
		for j, linea := range lineas(fila[1]) {
			p.Text(izquierdas[1], baseY+float64(j)*3.31, linea)
		}
		p.Text(izquierdas[2], baseY, fila[2])
	}
}
