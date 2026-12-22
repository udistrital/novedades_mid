package actaspdf

import (
	"fmt"
	"strings"
	"unicode"

	"codeberg.org/go-pdf/fpdf"
)

type filaActaTabular struct {
	rotulo          string
	valor           string
	resaltarValor   bool
	numeroDestacado bool
}

type palabraActaTabular struct {
	palabraEstilizada
	pegada bool
}

func (d *Documento) tablaActaTabular(filas []filaActaTabular) {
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
			imprimirLineaCeldaJustificada(p, linea, xTexto, yTexto, anchoValor-5.87, j < len(lineas)-1)
		}
		y += alto
	}
	p.SetY(y + 8.25)
}

func estiloActaTabular(negrita, cursiva int) string {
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

// parrafoActaTabular compone líneas justificadas y conserva los estilos por tramo.
func (d *Documento) parrafoActaTabular(texto string, x, ancho, espacio float64, numero int, viñeta bool) {
	d.parrafoActaTabularConUltimaJustificada(texto, x, ancho, espacio, numero, viñeta, false)
}

func (d *Documento) parrafoActaTabularConUltimaJustificada(texto string, x, ancho, espacio float64, numero int, viñeta, justificarUltima bool) {
	p := d.pdf
	p.SetCellMargin(0)
	palabras := make([]palabraActaTabular, 0)
	negrita, cursiva, ultima := 0, 0, 0
	espacioPendiente := true
	agregar := func(fragmento string) {
		estilo := estiloActaTabular(negrita, cursiva)
		p.SetFont("Roboto", estilo, d.fontSize)
		for i, palabra := range strings.Fields(fragmento) {
			pegada := i == 0 && len(palabras) > 0 && !espacioPendiente && !unicode.IsSpace([]rune(fragmento)[0])
			palabras = append(palabras, palabraActaTabular{palabraEstilizada{palabra, estilo, p.GetStringWidth(palabra)}, pegada})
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
	lineas := make([][]palabraActaTabular, 0)
	linea := make([]palabraActaTabular, 0)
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
				linea = []palabraActaTabular{anterior}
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
				numeralX := d.formato.Diseno.NumeralX
				if numeralX == 0 {
					numeralX = 30.10
				}
				p.Text(numeralX, y+d.formato.Diseno.BaseTexto, fmt.Sprintf("%d.", numero))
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
		if (indice < len(lineas)-1 || justificarUltima) && espacios > 0 {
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

func imprimirLineaCeldaJustificada(p *fpdf.Fpdf, texto string, x, y, ancho float64, justificar bool) {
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
