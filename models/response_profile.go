// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Profile corresponds to the C# class Profile.
type Profile struct {
	UserName      string   `json:"UserName,omitempty"`
	Email         string   `json:"Email,omitempty"`
	ContactPhone  string   `json:"ContactPhone,omitempty"`
	HasRegistered bool     `json:"HasRegistered"`
	LoginProvider string   `json:"LoginProvider,omitempty"`
	FiscalRegime  string   `json:"FiscalRegime,omitempty"`
	Rfc           string   `json:"Rfc,omitempty"`
	TaxName       string   `json:"TaxName,omitempty"`
	TaxAddress    *Address `json:"TaxAddress,omitempty"`
}
