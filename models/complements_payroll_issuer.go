// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// PayrollIssuer corresponds to the C# class Issuer.
type PayrollIssuer struct {
	EntitySncf           *EntitySncf `json:"EntitySNCF,omitempty"`
	Curp                 string      `json:"Curp,omitempty"`
	EmployerRegistration string      `json:"EmployerRegistration,omitempty"`
	FromEmployerRfc      string      `json:"FromEmployerRfc,omitempty"`
}
