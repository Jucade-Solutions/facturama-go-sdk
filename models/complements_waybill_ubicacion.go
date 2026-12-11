// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Ubicacion corresponds to the C# class Ubicacion.
type Ubicacion struct {
	Domicilio                   *Domicilio     `json:"Domicilio,omitempty"`
	TipoUbicacion               TipoUbicacion  `json:"TipoUbicacion"`
	IDUbicacion                 string         `json:"IDUbicacion,omitempty"`
	RFCRemitenteDestinatario    string         `json:"RFCRemitenteDestinatario,omitempty"`
	NombreRemitenteDestinatario string         `json:"NombreRemitenteDestinatario,omitempty"`
	NumRegIdTrib                string         `json:"NumRegIdTrib,omitempty"`
	ResidenciaFiscal            string         `json:"ResidenciaFiscal,omitempty"`
	NumEstacion                 string         `json:"NumEstacion,omitempty"`
	NombreEstacion              string         `json:"NombreEstacion,omitempty"`
	NavegacionTrafico           string         `json:"NavegacionTrafico,omitempty"`
	FechaHoraSalidaLlegada      datetime.Local `json:"FechaHoraSalidaLlegada"`
	TipoEstacion                string         `json:"TipoEstacion,omitempty"`
	DistanciaRecorrida          float64        `json:"DistanciaRecorrida"`
}
