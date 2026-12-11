// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// TiposFigura corresponds to the C# class TiposFigura.
type TiposFigura struct {
	PartesTransporte       []*PartesTransporte `json:"PartesTransporte,omitempty"`
	TipoFigura             string              `json:"TipoFigura,omitempty"`
	RFCFigura              string              `json:"RFCFigura,omitempty"`
	NumLicencia            string              `json:"NumLicencia,omitempty"`
	NombreFigura           string              `json:"NombreFigura,omitempty"`
	NumRegIdTribFigura     string              `json:"NumRegIdTribFigura,omitempty"`
	ResidenciaFiscalFigura string              `json:"ResidenciaFiscalFigura,omitempty"`
	Domicilio              *Domicilio          `json:"Domicilio,omitempty"`
}
