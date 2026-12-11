// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// TransporteMaritimo corresponds to the C# class TransporteMaritimo.
type TransporteMaritimo struct {
	PermSCT                string        `json:"PermSCT,omitempty"`
	NumPermisoSCT          string        `json:"NumPermisoSCT,omitempty"`
	NombreAseg             string        `json:"NombreAseg,omitempty"`
	NumPolizaSeguro        string        `json:"NumPolizaSeguro,omitempty"`
	TipoEmbarcacion        string        `json:"TipoEmbarcacion,omitempty"`
	Matricula              string        `json:"Matricula,omitempty"`
	NumeroOMI              string        `json:"NumeroOMI,omitempty"`
	AnioEmbarcacion        int           `json:"AnioEmbarcacion"`
	NombreEmbarc           string        `json:"NombreEmbarc,omitempty"`
	NacionalidadEmbarc     string        `json:"NacionalidadEmbarc,omitempty"`
	UnidadesDeArqBruto     float64       `json:"UnidadesDeArqBruto"`
	TipoCarga              string        `json:"TipoCarga,omitempty"`
	NumCertITC             string        `json:"NumCertITC,omitempty"`
	Eslora                 float64       `json:"Eslora"`
	Manga                  float64       `json:"Manga"`
	Calado                 float64       `json:"Calado"`
	Puntal                 float64       `json:"Puntal"`
	LineaNaviera           string        `json:"LineaNaviera,omitempty"`
	NombreAgenteNaviero    string        `json:"NombreAgenteNaviero,omitempty"`
	NumAutorizacionNaviero string        `json:"NumAutorizacionNaviero,omitempty"`
	NumViaje               string        `json:"NumViaje,omitempty"`
	NumConocEmbarc         string        `json:"NumConocEmbarc,omitempty"`
	PermisoTempNavegacion  string        `json:"PermisoTempNavegacion,omitempty"`
	Contenedor             []*Contenedor `json:"Contenedor,omitempty"`
}
