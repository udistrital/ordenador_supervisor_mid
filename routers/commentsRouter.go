package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context/param"
)

func init() {

    beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:OrdenadorController"] = append(beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:OrdenadorController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: `/:id`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:RolOrdenadorController"] = append(beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:RolOrdenadorController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: `/`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:RolOrdenadorController"] = append(beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:RolOrdenadorController"],
        beego.ControllerComments{
            Method: "GetActual",
            Router: `/actual`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:SupervisorController"] = append(beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:SupervisorController"],
        beego.ControllerComments{
            Method: "GetByDependencia",
            Router: `/dependencia`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:SupervisorController"] = append(beego.GlobalControllerRouter["github.com/udistrital/ordenador_supervisor_mid/controllers:SupervisorController"],
        beego.ControllerComments{
            Method: "GetByDocumento",
            Router: `/documento/:doc`,
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

}
