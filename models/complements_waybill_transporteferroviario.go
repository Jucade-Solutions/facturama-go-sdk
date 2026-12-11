// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// TransporteFerroviario corresponds to the C# class TransporteFerroviario.
type TransporteFerroviario struct {
	TipoDeServicio  string            `json:"TipoDeServicio,omitempty"`
	TipoDeTrafico   string            `json:"TipoDeTrafico,omitempty"`
	NombreAseg      string            `json:"NombreAseg,omitempty"`
	NumPolizaSeguro string            `json:"NumPolizaSeguro,omitempty"`
	Concesionario   string            `json:"Concesionario,omitempty"`
	DerechosDePaso  []*DerechosDePaso `json:"DerechosDePaso,omitempty"`
	Carro           []*Carro          `json:"Carro,omitempty"`
}

// DerechosDePaso corresponds to the C# class DerechosDePaso.
type DerechosDePaso struct {
	TipoDerechoDePaso string `json:"TipoDerechoDePaso,omitempty"`
	KilometrajePagado string `json:"KilometrajePagado,omitempty"`
}

// Carro corresponds to the C# class Carro.
type Carro struct {
	TipoCarro           string             `json:"TipoCarro,omitempty"`
	MatriculaCarro      string             `json:"MatriculaCarro,omitempty"`
	GuiaCarro           string             `json:"GuiaCarro,omitempty"`
	ToneladasNetasCarro float64            `json:"ToneladasNetasCarro"`
	Contenedor          []*CarroContenedor `json:"Contenedor,omitempty"`
}

// CarroContenedor corresponds to the C# class CarroContenedor.
type CarroContenedor struct {
	TipoContenedor      string  `json:"TipoContenedor,omitempty"`
	PesoContenedorVacio float64 `json:"PesoContenedorVacio"`
	PesoNetoMercancia   float64 `json:"PesoNetoMercancia"`
}
