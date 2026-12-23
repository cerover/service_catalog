package stories

import (
	servicecatalog "github.com/cerover/service_catalog"
	"webtyp.com/apptest"
	"webtyp.com/lang"
)

// ServiceWithoutPriceCannotBeActive: un servicio con precio 0 nace inactivo y no se puede activar, porque un
// servicio activo se reserva y se cobra.
var ServiceWithoutPriceCannotBeActive = apptest.Story[Given]{
	ID:   "H-CATALOG-02",
	Says: "Un servicio con precio 0 nace inactivo; intentar activarlo con precio 0 se rechaza",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		AddSpecialty(admin, "md", "Medicina general")
		AddInactiveService(admin, "MD002", "Evaluación sin costo", "0")
		admin.Check(servicecatalog.Service_.IsActive)
		admin.ExpectPageText(lang.Translate(string(servicecatalog.ErrActiveNeedsPrice)).String())
	},
}
