// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Totales corresponds to the C# class Totales.
type Totales struct {
	MontoTotOperacion float64        `json:"MontoTotOperacion"`
	MontoTotGrav      float64        `json:"MontoTotGrav"`
	MontoTotExent     float64        `json:"MontoTotExent"`
	MontoTotRet       float64        `json:"MontoTotRet"`
	ImpRetenidos      []*ImpRetenido `json:"ImpRetenidos,omitempty"`
}
