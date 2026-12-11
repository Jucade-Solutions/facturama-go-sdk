// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// TaxLegends corresponds to the C# class TaxLegends.
type TaxLegends struct {
	Legends []*Legend `json:"Legends,omitempty"`
}

// Legend corresponds to the C# class Legend.
type Legend struct {
	TaxProvision string `json:"TaxProvision,omitempty"`
	Norm         string `json:"Norm,omitempty"`
	Text         string `json:"Text,omitempty"`
}
