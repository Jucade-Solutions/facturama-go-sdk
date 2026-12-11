// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// CfdiMulti corresponds to the C# class CfdiMulti, which inherits from Cfdi.
type CfdiMulti struct {
	Cfdi
	Issuer  *Issuer `json:"Issuer,omitempty"`
	LogoUrl string  `json:"LogoUrl,omitempty"`
}

// Issuer corresponds to the C# class Issuer.
type Issuer struct {
	FiscalRegime string `json:"FiscalRegime,omitempty"`
	Rfc          string `json:"Rfc,omitempty"`
	Name         string `json:"Name,omitempty"`
}
