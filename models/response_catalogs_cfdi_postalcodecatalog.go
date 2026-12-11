// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// PostalCodeCatalog corresponds to the C# class PostalCodeCatalog, which inherits from CatalogViewModel.
type PostalCodeCatalog struct {
	CatalogViewModel
	StateCode        string `json:"StateCode,omitempty"`
	MunicipalityCode string `json:"MunicipalityCode,omitempty"`
	LocationCode     string `json:"LocationCode,omitempty"`
}
