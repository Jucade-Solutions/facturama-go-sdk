// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Autotransporte corresponds to the C# class Autotransporte.
type Autotransporte struct {
	PermSCT                 string                   `json:"PermSCT,omitempty"`
	NumPermisoSCT           string                   `json:"NumPermisoSCT,omitempty"`
	Seguros                 *Seguros                 `json:"Seguros,omitempty"`
	IdentificacionVehicular *IdentificacionVehicular `json:"IdentificacionVehicular,omitempty"`
	Remolques               []*Remolque              `json:"Remolques,omitempty"`
}
