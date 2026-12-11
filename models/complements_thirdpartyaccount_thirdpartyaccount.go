// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ThirdPartyAccountComplement corresponds to the C# class ThirdPartyAccount.
type ThirdPartyAccountComplement struct {
	Rfc                 string                  `json:"Rfc,omitempty"`
	Name                string                  `json:"Name,omitempty"`
	ThirdTaxInformation *Address                `json:"ThirdTaxInformation,omitempty"`
	CustomsInformation  *CustomsInformation     `json:"CustomsInformation,omitempty"`
	Parts               []*Part                 `json:"Parts,omitempty"`
	PropertyTaxNumber   string                  `json:"PropertyTaxNumber,omitempty"`
	Taxes               []*ThirdPartyAccountTax `json:"Taxes,omitempty"`
}
