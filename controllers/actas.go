package controllers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	"github.com/udistrital/novedades_mid/models"
	"github.com/udistrital/novedades_mid/services"
)

type ActasController struct {
	beego.Controller
}

func (c *ActasController) URLMapping() {
	c.Mapping("Generar", c.Generar)
}

// Generar construye en memoria el PDF del acta poscontractual solicitada y lo devuelve en base64.
// @Title GenerarActa
// @Description Genera un PDF en base64 para suspensión, reinicio, adición y prórroga, cesión o terminación y liquidación. El objeto datos depende de tipo_acta; consulte los ejemplos en examples/actas.
// @Accept json
// @Param body body models.GenerarActaRequest true "tipo_acta indica el formato; datos contiene los campos específicos del formato. Fechas YYYY-MM-DD y valores monetarios decimales."
// @Success 200 {object} models.ActaResponse PDF generado en base64 con los metadatos del acta.
// @Failure 400 JSON inválido; el cuerpo de respuesta sigue la estructura ErrorActaResponse.
// @Failure 422 Datos del acta inválidos; el cuerpo de respuesta incluye los campos con errores.
// @Failure 500 Generación cancelada o error interno; el cuerpo de respuesta sigue ErrorActaResponse.
// @router /generaracta [post]
func (c *ActasController) Generar() {
	var request models.GenerarActaRequest
	logs.Info("Generando acta con datos: %v", string(c.Ctx.Input.RequestBody))
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &request); err != nil {
		c.responderError(http.StatusBadRequest, "JSON inválido", nil)
		return
	}
	response, err := services.GenerarActa(c.Ctx.Request.Context(), request)
	if err != nil {
		var validation *models.ErrorValidacionActa
		if errors.As(err, &validation) {
			c.responderError(http.StatusUnprocessableEntity, "datos del acta inválidos", validation.Detalles)
			return
		}
		if errors.Is(err, c.Ctx.Request.Context().Err()) {
			c.responderError(http.StatusInternalServerError, "generación cancelada", nil)
			return
		}
		beego.Error("error generando acta: %v", err)
		c.responderError(http.StatusInternalServerError, "no fue posible generar el acta", nil)
		return
	}
	c.Ctx.Output.SetStatus(http.StatusOK)
	c.Data["json"] = response
	c.ServeJSON()
}

func (c *ActasController) responderError(status int, message string, details []models.DetalleValidacionActa) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = models.ErrorActaResponse{Success: false, Error: message, Detail: details}
	c.ServeJSON()
}
