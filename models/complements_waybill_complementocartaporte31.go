// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ComplementoCartaPorte31 corresponds to the C# class ComplementoCartaPorte31.
type ComplementoCartaPorte31 struct {
	IdCCP                string                `json:"IdCCP,omitempty"`
	TranspInternac       TranspInternac        `json:"TranspInternac"`
	RegimenesAduaneros   []*RegimenAduaneroCPP `json:"RegimensAduaneros,omitempty"`
	EntradaSalidaMerc    string                `json:"EntradaSalidaMerc,omitempty"`
	PaisOrigenDestino    string                `json:"PaisOrigenDestino,omitempty"`
	ViaEntradaSalida     string                `json:"ViaEntradaSalida,omitempty"`
	TotalDistRec         *float64              `json:"TotalDistRec,omitempty"`
	RegistroISTMO        *RegistroISTMO        `json:"RegistroISTMO,omitempty"`
	UbicacionPoloOrigen  string                `json:"UbicacionPoloOrigen,omitempty"`
	UbicacionPoloDestino string                `json:"UbicacionPoloDestino,omitempty"`
	Ubicaciones          []*Ubicacion          `json:"Ubicaciones,omitempty"`
	Mercancias           *Mercancias           `json:"Mercancias,omitempty"`
	FiguraTransporte     []*TiposFigura        `json:"FiguraTransporte,omitempty"`
}
