// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// CurrencyCatalog corresponds to the C# class CurrencyCatalog, which inherits from CatalogViewModel.
type CurrencyCatalog struct {
	CatalogViewModel
	Decimals      float64 `json:"Decimals"`
	PrecisionRate float64 `json:"PrecisionRate"`
}

// ProductServicesCatalog corresponds to the C# class ProductServicesCatalog, which inherits from CatalogViewModel.
type ProductServicesCatalog struct {
	CatalogViewModel
	IncludeIva  string `json:"IncludeIva,omitempty"`
	IncludeIeps string `json:"IncludeIeps,omitempty"`
	Complement  string `json:"Complement,omitempty"`
}

// CfdiTypesCatalog corresponds to the C# class CfdiTypesCatalog, which inherits from CatalogViewModel.
type CfdiTypesCatalog struct {
	CatalogViewModel
	NameId int `json:"NameId"`
}

// UnitCatalog corresponds to the C# class UnitCatalog, which inherits from CatalogViewModel.
type UnitCatalog struct {
	CatalogViewModel
	ShortName string `json:"ShortName,omitempty"`
}
