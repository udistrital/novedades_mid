package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/astaxie/beego"
)

func payloadEndpoint() map[string]interface{} {
	person := func(name string) map[string]interface{} {
		return map[string]interface{}{"nombre": name, "documento": "1010101010"}
	}
	return map[string]interface{}{
		"tipo_acta": "suspension",
		"datos": map[string]interface{}{
			"contrato": map[string]interface{}{
				"numero_contrato": "1234", "vigencia": 2024, "objeto_contrato": "Apoyo administrativo",
				"valor_contrato": "10000000", "plazo": "tres meses", "fecha_suscripcion": "2024-02-05",
				"fecha_inicio": "2024-03-01", "contratista": person("Juan Pérez"),
				"supervisor": person("María Supervisor"), "ordenador": person("Ana Ordenador"),
			},
			"fecha_inicio_suspension": "2024-04-10", "fecha_fin_suspension": "2024-04-30",
			"fecha_solicitud": "2024-04-05", "numero_oficio_supervisor": "OF-456",
			"fecha_oficio_supervisor": "2024-04-06", "numero_oficio_ordenador": "OF-789",
			"fecha_oficio_ordenador": "2024-04-08",
		},
	}
}

func TestEndpointGenerarActa(t *testing.T) {
	body, _ := json.Marshal(payloadEndpoint())
	request, _ := http.NewRequest(http.MethodPost, "/v1/novedad/generaracta", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	beego.BeeApp.Handlers.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Success    bool   `json:"success"`
		FileBase64 string `json:"file_base64"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if !response.Success || response.FileBase64 == "" {
		t.Fatalf("respuesta incompleta: %s", recorder.Body.String())
	}
}

func TestEndpointRechazaJSONInvalido(t *testing.T) {
	request, _ := http.NewRequest(http.MethodPost, "/v1/novedad/generaracta", bytes.NewBufferString(`{"tipo_acta":`))
	recorder := httptest.NewRecorder()
	beego.BeeApp.Handlers.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
