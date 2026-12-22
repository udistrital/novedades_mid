package actaspdf

import (
	"bytes"
	_ "embed"
	"strings"

	"codeberg.org/go-pdf/fpdf"
)

//go:embed assets/suspension_sigud.png
var logoSIGUD []byte

func (d *Documento) dibujarCabeceraSuspension() {
	p := d.pdf
	c := d.formato.Diseno.CabeceraTabla
	x, y := c.X, c.Y
	w := c.Anchos[0] + c.Anchos[1] + c.Anchos[2] + c.Anchos[3]
	h := c.Alturas[0] + c.Alturas[1] + c.Alturas[2]
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(c.Borde)
	p.Rect(x, y, w, h, "D")
	pos := x
	for i := 0; i < 3; i++ {
		pos += c.Anchos[i]
		p.Line(pos, y, pos, y+h)
	}
	medioInicio := x + c.Anchos[0]
	medioFin := medioInicio + c.Anchos[1] + c.Anchos[2]
	p.Line(medioInicio, y+c.Alturas[0], medioFin, y+c.Alturas[0])
	p.Line(medioInicio, y+c.Alturas[0]+c.Alturas[1], medioFin, y+c.Alturas[0]+c.Alturas[1])
	opciones := fpdf.ImageOptions{ImageType: "PNG"}
	p.RegisterImageOptionsReader("escudo-suspension", opciones, bytes.NewReader(logoProrroga()))
	p.ImageOptions("escudo-suspension", c.EscudoX, c.EscudoY, c.EscudoAncho, c.EscudoAlto, false, opciones, 0, "")
	p.RegisterImageOptionsReader("sigud-suspension", opciones, bytes.NewReader(logoSIGUD))
	p.ImageOptions("sigud-suspension", c.MarcaX, c.MarcaY, c.MarcaAncho, c.MarcaAlto, false, opciones, 0, "")
	centro := func(texto string, columna int, arriba, paso float64, negrita bool) {
		fuente := ""
		if negrita {
			fuente = "B"
		}
		p.SetFont(d.formato.Diseno.Fuente, fuente, 9)
		inicio := x
		for i := 0; i < columna; i++ {
			inicio += c.Anchos[i]
		}
		p.Text(inicio+(c.Anchos[columna]-p.GetStringWidth(texto))/2, arriba+paso, texto)
	}
	centro(d.formato.Titulo, 1, y, 3.99, true)
	centro("Macroproceso: "+d.formato.Macroproceso, 1, y+c.Alturas[0], 4.09, false)
	centro("Proceso: "+d.formato.Proceso, 1, y+c.Alturas[0]+c.Alturas[1], 3.86, false)
	p.SetFont(d.formato.Diseno.Fuente, "", 9)
	xCodigo := medioInicio + c.Anchos[1] + 1.87
	p.Text(xCodigo, y+3.99, "Código: "+d.formato.Codigo)
	p.Text(xCodigo, y+c.Alturas[0]+4.80, "Versión: "+d.formato.Version)
	p.Text(xCodigo, y+c.Alturas[0]+c.Alturas[1]+3.86, "Fecha de Aprobación:")
	p.Text(xCodigo, y+c.Alturas[0]+c.Alturas[1]+7.81, d.formato.FechaAprobacion)
	p.SetY(d.formato.Diseno.MargenSuperior)
}

type filaSuspension struct {
	rotulo        string
	valor         string
	resaltarValor bool
}

func (d *Documento) tablaSuspension(filas []filaSuspension) {
	p := d.pdf
	diseno := d.formato.Diseno
	x, y := diseno.MargenHorizontal, 38.98
	anchoRotulo, anchoValor := 45.51, 134.76
	p.SetLineWidth(0.35)
	p.SetDrawColor(0, 0, 0)
	for i, fila := range filas {
		p.SetFont(diseno.Fuente, "", 8)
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
		p.SetFont(diseno.Fuente, "B", 8)
		p.Text(x+3.53, y+3.5, fila.rotulo)
		estilo := ""
		if fila.resaltarValor {
			estilo = "B"
		}
		p.SetFont(diseno.Fuente, estilo, 8)
		for j, linea := range lineas {
			imprimirLineaCeldaSuspension(p, linea, x+anchoRotulo+3.53, y+3.5+float64(j)*3.31, 128.9, j < len(lineas)-1)
		}
		y += alto
	}
	p.SetY(y + 8.25)
}

func imprimirLineaCeldaSuspension(p *fpdf.Fpdf, texto string, x, y, ancho float64, justificar bool) {
	palabras := strings.Fields(texto)
	if !justificar || len(palabras) < 2 {
		p.Text(x, y, texto)
		return
	}
	suma := 0.0
	for _, palabra := range palabras {
		suma += p.GetStringWidth(palabra)
	}
	separacion := (ancho - suma) / float64(len(palabras)-1)
	if separacion < p.GetStringWidth(" ") {
		separacion = p.GetStringWidth(" ")
	}
	for _, palabra := range palabras {
		p.Text(x, y, palabra)
		x += p.GetStringWidth(palabra) + separacion
	}
}

func (d *Documento) firmasSuspension(ordenador, supervisor, contratista string) {
	p := d.pdf
	diseno := d.formato.Diseno
	firmar := func(x, y float64, nombre, rol string) {
		p.SetFont(diseno.Fuente, "", 8)
		p.Text(x, y, "______________________________________")
		p.Text(x, y+4.76, nombre)
		p.Text(x, y+9.52, rol)
	}
	firmar(28.22, 178.01, ordenador, "Ordenador de Gasto")
	firmar(126.29, 178.01, supervisor, "Supervisor")
	firmar(28.22, 202.01, contratista, "Contratista")
}

func (d *Documento) revisionSuspension(elaboro, aprobo string) {
	p := d.pdf
	diseno := d.formato.Diseno
	x := []float64{19.52, 45.63, 94.54, 143.70}
	filas := [][]string{
		{"Proyectó", elaboro, "Abogado Oficina de Contratación"},
		{"Aprobó", aprobo, "Jefe Oficina de Contratación"},
	}
	p.SetFont(diseno.Fuente, "", 8)
	lineasAprobacion := p.SplitText(strings.TrimSpace(aprobo), 47.91)
	altoAprobacion := 5.07
	if len(lineasAprobacion) > 1 {
		altoAprobacion += float64(len(lineasAprobacion)-1) * 3.31
	}
	inicioX, inicioY := 17.64, 221.42
	ancho := 180.27
	alto := 10.14 + altoAprobacion
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.35)
	p.Rect(inicioX, inicioY, ancho, alto, "D")
	for _, separador := range []float64{43.75, 92.78, 141.82} {
		p.Line(separador, inicioY, separador, inicioY+alto)
	}
	p.Line(inicioX, inicioY+5.07, inicioX+ancho, inicioY+5.07)
	p.Line(inicioX, inicioY+10.14, inicioX+ancho, inicioY+10.14)
	p.SetFont(diseno.Fuente, "B", 8)
	for i, valor := range []string{"Nombre", "Cargo", "Firma"} {
		p.Text(x[i+1], 224.8, valor)
	}
	for i, fila := range filas {
		y := 230.04 + float64(i)*5
		p.SetFont(diseno.Fuente, "B", 8)
		p.Text(x[0], y, fila[0])
		p.SetFont(diseno.Fuente, "", 8)
		for j, linea := range p.SplitText(strings.TrimSpace(fila[1]), x[2]-x[1]-1) {
			p.Text(x[1], y+float64(j)*3.3, linea)
		}
		p.Text(x[2], y, fila[2])
	}
}
