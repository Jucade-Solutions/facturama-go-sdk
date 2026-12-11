// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Client corresponds to the C# class Client.
type Client struct {
	Id           string   `json:"Id,omitempty"`
	Email        string   `json:"Email,omitempty"`
	EmailOp1     string   `json:"EmailOp1,omitempty"`
	EmailOp2     string   `json:"EmailOp2,omitempty"`
	Address      *Address `json:"Address,omitempty"`
	Rfc          string   `json:"Rfc,omitempty"`
	Name         string   `json:"Name,omitempty"`
	CfdiUse      string   `json:"CfdiUse,omitempty"`
	FiscalRegime string   `json:"FiscalRegime,omitempty"`
	TaxZipCode   string   `json:"TaxZipCode,omitempty"`
	TaxResidence string   `json:"TaxResidence,omitempty"`
	NumRegIdTrib string   `json:"NumRegIdTrib,omitempty"`
}
