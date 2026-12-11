// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Contenedor corresponds to the C# class Contenedor.
type Contenedor struct {
	MatriculaContenedor   string          `json:"MatriculaContenedor,omitempty"`
	TipoContenedor        string          `json:"TipoContenedor,omitempty"`
	NumPrecinto           string          `json:"NumPrecinto,omitempty"`
	IdCCPRelacionado      string          `json:"IdCCPRelacionado,omitempty"`
	PlacaVMCCP            string          `json:"PlacaVMCCP,omitempty"`
	FechaCertificacionCCP datetime.Local  `json:"FechaCertificacionCCP"`
	RemolquesCCP          []*RemolquesCCP `json:"RemolquesCCP,omitempty"`
}
