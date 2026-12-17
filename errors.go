package servicecatalog

import (
	"webtyp.com/model"
)

const (
	ErrNotFound           model.NotFound = "service not found"
	ErrSpecialtyNotFound  model.NotFound = "specialty not found"
	ErrSupplyLineNotFound model.NotFound = "supply line not found"

	ErrAlreadyExists         model.Conflict = "duplicate service"
	ErrSpecialtyPrefixExists model.Conflict = "duplicate prefix"
	ErrSupplyLineExists      model.Conflict = "duplicate supply line"

	ErrSpecialtyInUse      model.Invalid = "specialty in use"
	ErrQuantity            model.Invalid = "quantity must be greater than zero"
	ErrUnsupportedCurrency model.Invalid = "unsupported currency"
	// ErrActiveNeedsPrice: un servicio activo se puede reservar y cobrar, así que necesita precio. Uno sin precio
	// todavía (por ejemplo, recién importado) se guarda inactivo hasta que alguien le ponga el precio.
	ErrActiveNeedsPrice model.Invalid = "active service needs a price"

	ErrCannotRead model.Invalid = "service_catalog: cannot read the request"
)
