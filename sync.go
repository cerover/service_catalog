package servicecatalog

import (
	"webtyp.com/dbsync"
	"webtyp.com/model"
)

// SyncTables son las tablas de este módulo que un equipo guarda sin conexión (las mismas de SyncRules).
// Ejemplo: browser.Module{Offline: …, Tables: servicecatalog.SyncTables}
var SyncTables = []func() model.Model{func() model.Model { return &Service{} }}

// SyncRules dice qué baja al equipo (D22): todos los servicios, con nombre, precio, moneda y si está activo (la agenda
// muestra el nombre del servicio de cada reserva). Son pocos y no son datos de personas.
// Ejemplo: Offline: func(backend.Deps) ([]dbsync.Rule, error) { return servicecatalog.SyncRules(), nil }
func SyncRules() []dbsync.Rule {
	return []dbsync.Rule{{
		Model:    SyncTables[0],
		Resource: model.Resource(ServiceModel.Name),
		Fields: func(string) ([]string, error) {
			return []string{Service_.Id, Service_.TenantId, Service_.Name, Service_.Price, Service_.Currency, Service_.IsActive}, nil
		},
	}}
}
