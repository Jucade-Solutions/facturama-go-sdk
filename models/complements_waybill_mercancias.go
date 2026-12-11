// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Mercancias corresponds to the C# class Mercancias.
type Mercancias struct {
	PesoBrutoTotal                        float64                `json:"PesoBrutoTotal"`
	UnidadPeso                            string                 `json:"UnidadPeso,omitempty"`
	PesoNetoTotal                         float64                `json:"PesoNetoTotal"`
	NumTotalMercancias                    int                    `json:"NumTotalMercancias"`
	CargoPorTasacion                      float64                `json:"CargoPorTasacion"`
	LogisticaInversaRecoleccionDevolucion string                 `json:"LogisticaInversaRecoleccionDevolucion,omitempty"`
	Mercancia                             []*Mercancia           `json:"Mercancia,omitempty"`
	Autotransporte                        *Autotransporte        `json:"Autotransporte,omitempty"`
	TransporteMaritimo                    *TransporteMaritimo    `json:"TransporteMaritimo,omitempty"`
	TransporteAereo                       *TransporteAereo       `json:"TransporteAereo,omitempty"`
	TransporteFerroviario                 *TransporteFerroviario `json:"TransporteFerroviario,omitempty"`
}
