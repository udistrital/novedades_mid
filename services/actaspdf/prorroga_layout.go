package actaspdf

import (
	"fmt"
	"regexp"
	"strings"
)

type palabraEstilizada struct {
	texto  string
	estilo string
	ancho  float64
}

var etiquetaEstilo = regexp.MustCompile(`(?i)</?[bi]>`)

func plazoReferencia(meses, dias int) string {
	mes := strings.ToUpper(numeroEspanol(int64(meses)))
	dia := strings.ToUpper(numeroEspanol(int64(dias)))
	if meses == 1 {
		mes = "UN"
	}
	if dias == 1 {
		dia = "UN"
	}
	return fmt.Sprintf("%s ( %d ) MESES Y %s ( %d ) DÍAS", mes, meses, dia, dias)
}

// parrafoReferencia compone líneas justificadas conservando Medium e Italic.
// El número opcional se sitúa fuera del ancho del considerando.
func (d *Documento) parrafoReferencia(texto string, numero int, espacio float64) {
	p := d.pdf
	formato := d.formato.Diseno
	x := formato.MargenHorizontal
	if numero != 0 {
		x += formato.SangriaConsiderando
	}
	ancho := pageWidth - formato.MargenDerecho - x
	p.SetCellMargin(0)
	palabras := make([]palabraEstilizada, 0)
	estilo := ""
	ultima := 0
	for _, pos := range etiquetaEstilo.FindAllStringIndex(texto, -1) {
		for _, palabra := range strings.Fields(texto[ultima:pos[0]]) {
			p.SetFont(formato.Fuente, estilo, d.fontSize)
			palabras = append(palabras, palabraEstilizada{palabra, estilo, p.GetStringWidth(palabra)})
		}
		etiqueta := strings.ToLower(texto[pos[0]:pos[1]])
		switch etiqueta {
		case "<b>":
			estilo = "B"
		case "<i>":
			estilo = "I"
		default:
			estilo = ""
		}
		ultima = pos[1]
	}
	for _, palabra := range strings.Fields(texto[ultima:]) {
		p.SetFont(formato.Fuente, estilo, d.fontSize)
		palabras = append(palabras, palabraEstilizada{palabra, estilo, p.GetStringWidth(palabra)})
	}
	p.SetFont(formato.Fuente, "", d.fontSize)
	espacioNormal := p.GetStringWidth(" ")
	lineas := make([][]palabraEstilizada, 0)
	linea := make([]palabraEstilizada, 0)
	ocupado := 0.0
	for _, palabra := range palabras {
		adicional := palabra.ancho
		if len(linea) > 0 {
			adicional += espacioNormal
		}
		if ocupado+adicional > ancho && len(linea) > 0 {
			lineas = append(lineas, linea)
			linea = make([]palabraEstilizada, 0)
			ocupado = 0
			adicional = palabra.ancho
		}
		linea = append(linea, palabra)
		ocupado += adicional
	}
	if len(linea) > 0 {
		lineas = append(lineas, linea)
	}
	for indice, linea := range lineas {
		if p.GetY()+formato.Interlineado > pageHeight-formato.MargenInferior {
			p.AddPage()
		}
		y := p.GetY()
		if numero > 0 && indice == 0 {
			p.SetFont(formato.Fuente, "", d.fontSize)
			p.Text(formato.MargenHorizontal, y+formato.BaseTexto, fmt.Sprintf("%d.", numero))
		}
		anchoTexto := 0.0
		for _, palabra := range linea {
			anchoTexto += palabra.ancho
		}
		separacion := espacioNormal
		if indice < len(lineas)-1 && len(linea) > 1 {
			separacion = (ancho - anchoTexto) / float64(len(linea)-1)
		}
		posicion := x
		for _, palabra := range linea {
			p.SetFont(formato.Fuente, palabra.estilo, d.fontSize)
			p.Text(posicion, y+formato.BaseTexto, palabra.texto)
			posicion += palabra.ancho + separacion
		}
		p.SetY(y + formato.Interlineado)
	}
	p.SetY(p.GetY() + espacio)
}

func (d *Documento) firmasReferencia(ordenador, rol, contratista string) {
	p := d.pdf
	p.AddPage()
	diseno := d.formato.Diseno
	columnas := []float64{diseno.MargenHorizontal, 109.36}
	for indice, x := range columnas {
		p.SetFont(diseno.Fuente, "", 9)
		p.Text(x, 65.5, "______________________________________")
		p.SetFont(diseno.Fuente, "B", 9)
		if indice == 0 {
			p.Text(x, 69.22, ordenador)
			p.SetFont(diseno.Fuente, "", 9)
			p.Text(x, 72.94, rol)
			p.Text(x, 76.66, "La Universidad")
		} else {
			p.Text(x, 69.22, contratista)
			p.SetFont(diseno.Fuente, "", 9)
			p.Text(x, 72.94, "El Contratista")
		}
	}
}

func (d *Documento) revisionReferencia(elaboro, aprobo string) {
	p := d.pdf
	diseno := d.formato.Diseno
	x := []float64{19.52, 45.63, 94.54, 143.70}
	encabezados := []string{"Nombre", "Cargo", "Firma"}
	p.SetFont(diseno.Fuente, "B", 8)
	for i, valor := range encabezados {
		p.Text(x[i+1], 95.0, valor)
	}
	filas := [][]string{
		{"Proyectó", elaboro, "Abogado Oficina de Contratación"},
		{"Aprobó", aprobo, "Jefe Oficina de Contratación"},
	}
	for indice, fila := range filas {
		y := 100.0 + float64(indice)*5.0
		p.SetFont(diseno.Fuente, "B", 8)
		p.Text(x[0], y, fila[0])
		p.SetFont(diseno.Fuente, "", 8)
		for linea, nombre := range p.SplitText(fila[1], x[2]-x[1]-1) {
			p.Text(x[1], y+float64(linea)*3.3, nombre)
		}
		p.Text(x[2], y, fila[2])
	}
}
