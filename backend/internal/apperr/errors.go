// Package apperr contine erorile aplicatiei, folosite de toate straturile.
package apperr

import "errors"

var (
	ErrNotFound  = errors.New("resursa nu exista")
	ErrForbidden = errors.New("nu ai voie sa faci asta")
	ErrConflict  = errors.New("exista deja")
)
