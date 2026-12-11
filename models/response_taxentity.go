// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ResponseTaxEntity corresponds to the C# class TaxEntity.
type ResponseTaxEntity struct {
	FiscalRegime  string       `json:"FiscalRegime,omitempty"`
	ComercialName string       `json:"ComercialName,omitempty"`
	Rfc           string       `json:"Rfc,omitempty"`
	TaxName       string       `json:"TaxName,omitempty"`
	Email         string       `json:"Email,omitempty"`
	Phone         string       `json:"Phone,omitempty"`
	TaxAddress    *Address     `json:"TaxAddress,omitempty"`
	IssuedIn      *Address     `json:"IssuedIn,omitempty"`
	Csd           *ResponseCsd `json:"Csd,omitempty"`
	PasswordSat   string       `json:"PasswordSat,omitempty"`
	UrlLogo       string       `json:"UrlLogo,omitempty"`
}
