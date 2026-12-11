// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// DetallesDelServicio corresponds to the C# class DetallesDelServicio.
type DetallesDelServicio struct {
	ImpuestosTrasladadosdelServicio *ImpuestosTrasladadosdelServicio `json:"ImpuestosTrasladadosdelServicio,omitempty"`
	ContribucionGubernamental       *ContribucionGubernamental       `json:"ContribucionGubernamental,omitempty"`
	ComisionDelServicio             *ComisionDelServicio             `json:"ComisionDelServicio,omitempty"`
	FormaPagoServ                   string                           `json:"FormaPagoServ,omitempty"`
	TipoDeServ                      string                           `json:"TipoDeServ,omitempty"`
	SubTipServ                      string                           `json:"SubTipServ,omitempty"`
	RfcTerceroAutorizado            string                           `json:"RfcTerceroAutorizado,omitempty"`
	FechaServ                       string                           `json:"FechaServ,omitempty"`
	PrecioServSinIva                float64                          `json:"PrecioServSinIva"`
}
