// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ServiciosPlataformasTecnologicas corresponds to the C# class ServiciosPlataformasTecnologicas.
type ServiciosPlataformasTecnologicas struct {
	Servicios                         []*DetallesDelServicio `json:"Servicios,omitempty"`
	Periodicidad                      string                 `json:"Periodicidad,omitempty"`
	NumServ                           int                    `json:"NumServ"`
	MontToServSIva                    float64                `json:"MontToServSIva"`
	TotalIvaTrasladado                float64                `json:"TotalIvaTrasladado"`
	TotalIvaRetenido                  float64                `json:"TotalIvaRetenido"`
	TotalIsrRetenido                  float64                `json:"TotalIsrRetenido"`
	DifIvaEntregadoPrestServ          float64                `json:"DifIvaEntregadoPrestServ"`
	MonTotalporUsoPlataforma          float64                `json:"MonTotalporUsoPlataforma"`
	MonTotalContribucionGubernamental *float64               `json:"MonTotalContribucionGubernamental,omitempty"`
}
