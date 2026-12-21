// @APIVersion 0.0.1
// @Title Ordenadores y Supervisores MID API
// @Description API Beego para la consulta de ordenadores y supervisores para ARGOv2
// @Contact computo@udistrital.edu.co
// @License Apache 2.0
// @LicenseUrl http://www.apache.org/licenses/LICENSE-2.0.html
package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/ordenador_supervisor_mid/controllers"
)

func init() {
	ns := beego.NewNamespace("/v1",

		beego.NSNamespace("/ordenadores",
			beego.NSInclude(
				&controllers.OrdenadorController{},
			),
		),
		beego.NSNamespace("/supervisores",
			beego.NSInclude(
				&controllers.SupervisorController{},
			),
		),
		beego.NSNamespace("/rol-ordenador",
			beego.NSInclude(
				&controllers.RolOrdenadorController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
