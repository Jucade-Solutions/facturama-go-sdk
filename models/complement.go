// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Complement corresponds to the C# class Complement.
type Complement struct {
	TaxStamp         *TaxStamp                `json:"TaxStamp,omitempty"`
	Payments         []*Payment               `json:"Payments,omitempty"`
	Payroll          *Payroll                 `json:"Payroll,omitempty"`
	CartaPorte20     *ComplementoCartaPorte20 `json:"CartaPorte20,omitempty"`
	CartaPorte30     *ComplementoCartaPorte30 `json:"CartaPorte30,omitempty"`
	CartaPorte31     *ComplementoCartaPorte31 `json:"CartaPorte31,omitempty"`
	TaxLegends       *TaxLegends              `json:"TaxLegends,omitempty"`
	Donation         *Donation                `json:"Donation,omitempty"`
	ForeignTrade     *ForeignTrade            `json:"ForeignTrade,omitempty"`
	NotariosPublicos *NotariosPublicos        `json:"NotariosPublicos,omitempty"`
}
