// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Receiver corresponds to the C# class Receiver.
type Receiver struct {
	Id                    string   `json:"Id,omitempty"`
	Rfc                   string   `json:"Rfc,omitempty"`
	Name                  string   `json:"Name,omitempty"`
	CfdiUse               string   `json:"CfdiUse,omitempty"`
	FiscalRegime          string   `json:"FiscalRegime,omitempty"`
	TaxZipCode            string   `json:"TaxZipCode,omitempty"`
	TaxResidence          string   `json:"TaxResidence,omitempty"`
	TaxRegistrationNumber string   `json:"TaxRegistrationNumber,omitempty"`
	Address               *Address `json:"Address,omitempty"`
}
