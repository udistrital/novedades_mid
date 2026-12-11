package routers

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context/param"
)

func init() {

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ActasController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ActasController"],
		beego.ControllerComments{
			Method:           "Generar",
			Router:           "/generaracta",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:CambioEstadoContratoValidoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:CambioEstadoContratoValidoController"],
		beego.ControllerComments{
			Method:           "ValidarCambioEstado",
			Router:           "/",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"],
		beego.ControllerComments{
			Method:           "Post",
			Router:           "/",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"],
		beego.ControllerComments{
			Method:           "GetOne",
			Router:           "/:enlace",
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:GestorDocumentalController"],
		beego.ControllerComments{
			Method:           "Put",
			Router:           "/:url",
			AllowHTTPMethods: []string{"put"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "Post",
			Router:           "/",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "GetAll",
			Router:           "/",
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "Delete",
			Router:           "/:id",
			AllowHTTPMethods: []string{"delete"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "Patch",
			Router:           "/:id",
			AllowHTTPMethods: []string{"patch"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "GetOne",
			Router:           "/:id/:vigencia",
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:NovedadesController"],
		beego.ControllerComments{
			Method:           "Put",
			Router:           "/:id/:vigencia",
			AllowHTTPMethods: []string{"put"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:RegistroNovedadController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:RegistroNovedadController"],
		beego.ControllerComments{
			Method:           "PostRegistroNovedad",
			Router:           "/",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"],
		beego.ControllerComments{
			Method:           "Post",
			Router:           "/",
			AllowHTTPMethods: []string{"post"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"],
		beego.ControllerComments{
			Method:           "GetAll",
			Router:           "/",
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"],
		beego.ControllerComments{
			Method:           "GetOne",
			Router:           "/:id",
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"],
		beego.ControllerComments{
			Method:           "Put",
			Router:           "/:id",
			AllowHTTPMethods: []string{"put"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/novedades_mid/controllers:ReplicaController"],
		beego.ControllerComments{
			Method:           "Delete",
			Router:           "/:id",
			AllowHTTPMethods: []string{"delete"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

}
