// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// RegistroISTMO corresponds to the C# enum RegistroISTMO.
type RegistroISTMO string

const ()

// ComplementoCartaPorte30 corresponds to the C# class ComplementoCartaPorte30.
type ComplementoCartaPorte30 struct {
	IdCCP                string         `json:"IdCCP,omitempty"`
	TranspInternac       TranspInternac `json:"TranspInternac"`
	RegimenAduanero      string         `json:"RegimenAduanero,omitempty"`
	EntradaSalidaMerc    string         `json:"EntradaSalidaMerc,omitempty"`
	PaisOrigenDestino    string         `json:"PaisOrigenDestino,omitempty"`
	ViaEntradaSalida     string         `json:"ViaEntradaSalida,omitempty"`
	TotalDistRec         *float64       `json:"TotalDistRec,omitempty"`
	RegistroISTMO        *RegistroISTMO `json:"RegistroISTMO,omitempty"`
	UbicacionPoloOrigen  string         `json:"UbicacionPoloOrigen,omitempty"`
	UbicacionPoloDestino string         `json:"UbicacionPoloDestino,omitempty"`
	Ubicaciones          []*Ubicacion   `json:"Ubicaciones,omitempty"`
	Mercancias           *Mercancias    `json:"Mercancias,omitempty"`
	FiguraTransporte     []*TiposFigura `json:"FiguraTransporte,omitempty"`
}
