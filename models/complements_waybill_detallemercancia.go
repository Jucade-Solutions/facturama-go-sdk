// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// DetalleMercancia corresponds to the C# class DetalleMercancia.
type DetalleMercancia struct {
	UnidadPesoMerc string  `json:"UnidadPesoMerc,omitempty"`
	PesoBruto      float64 `json:"PesoBruto"`
	PesoNeto       float64 `json:"PesoNeto"`
	PesoTara       float64 `json:"PesoTara"`
	NumPiezas      int     `json:"NumPiezas"`
}
