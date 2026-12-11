// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// TranspInternac corresponds to the C# enum TranspInternac.
type TranspInternac string

const (
	TranspInternacSi TranspInternac = "Si"
	TranspInternacNo TranspInternac = "No"
)

// TipoUbicacion corresponds to the C# enum TipoUbicacion.
type TipoUbicacion string

const (
	TipoUbicacionOrigen  TipoUbicacion = "Origen"
	TipoUbicacionDestino TipoUbicacion = "Destino"
)

// ComplementoCartaPorte20 corresponds to the C# class ComplementoCartaPorte20.
type ComplementoCartaPorte20 struct {
	TranspInternac    TranspInternac `json:"TranspInternac"`
	EntradaSalidaMerc string         `json:"EntradaSalidaMerc,omitempty"`
	PaisOrigenDestino string         `json:"PaisOrigenDestino,omitempty"`
	ViaEntradaSalida  string         `json:"ViaEntradaSalida,omitempty"`
	TotalDistRec      *float64       `json:"TotalDistRec,omitempty"`
	Ubicaciones       []*Ubicacion   `json:"Ubicaciones,omitempty"`
	Mercancias        *Mercancias    `json:"Mercancias,omitempty"`
	FiguraTransporte  []*TiposFigura `json:"FiguraTransporte,omitempty"`
}
