// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// NotariosPublicos corresponds to the C# class NotariosPublicos.
type NotariosPublicos struct {
	Version          string            `json:"Version,omitempty"`
	DatosOperacion   *DatosOperacion   `json:"DatosOperacion,omitempty"`
	DatosNotario     *DatosNotario     `json:"DatosNotario,omitempty"`
	DescInmuebles    []*DescInmuebles  `json:"DescInmuebles,omitempty"`
	DatosEnajenante  *DatosEnajenante  `json:"DatosEnajenante,omitempty"`
	DatosAdquiriente *DatosAdquiriente `json:"DatosAdquiriente,omitempty"`
}

// DatosOperacion corresponds to the C# class DatosOperacion.
type DatosOperacion struct {
	NumInstrumentoNotarial string `json:"NumInstrumentoNotarial,omitempty"`
	FechaInstNotarial      string `json:"FechaInstNotarial,omitempty"`
	MontoOperacion         string `json:"MontoOperacion,omitempty"`
	Subtotal               string `json:"Subtotal,omitempty"`
	IVA                    string `json:"IVA,omitempty"`
}

// DatosNotario corresponds to the C# class DatosNotario.
type DatosNotario struct {
	CURP              string `json:"CURP,omitempty"`
	NumNotaria        string `json:"NumNotaria,omitempty"`
	EntidadFederativa string `json:"EntidadFederativa,omitempty"`
	Adscripcion       string `json:"Adscripcion,omitempty"`
}

// DescInmuebles corresponds to the C# class DescInmuebles.
type DescInmuebles struct {
	TipoInmueble string `json:"TipoInmueble,omitempty"`
	Calle        string `json:"Calle,omitempty"`
	Municipio    string `json:"Municipio,omitempty"`
	Estado       string `json:"Estado,omitempty"`
	Pais         string `json:"Pais,omitempty"`
	CodigoPostal string `json:"CodigoPostal,omitempty"`
}

// DatosEnajenante corresponds to the C# class DatosEnajenante.
type DatosEnajenante struct {
	CoproSocConyugalE string                `json:"CoproSocConyugalE,omitempty"`
	Item              *NotariosPublicosItem `json:"Item,omitempty"`
}

// DatosAdquiriente corresponds to the C# class DatosAdquiriente.
type DatosAdquiriente struct {
	CoproSocConyugalE string                `json:"CoproSocConyugalE,omitempty"`
	Item              *NotariosPublicosItem `json:"Item,omitempty"`
}

// NotariosPublicosItem corresponds to the C# class Item.
type NotariosPublicosItem struct {
	Nombre               string                  `json:"Nombre,omitempty"`
	ApellidoPaterno      string                  `json:"ApellidoPaterno,omitempty"`
	RFC                  string                  `json:"RFC,omitempty"`
	CURP                 string                  `json:"CURP,omitempty"`
	DatosEnajenanteCopSC []*DatosEnajenanteCopSC `json:"DatosEnajenanteCopSC,omitempty"`
}

// DatosEnajenanteCopSC corresponds to the C# class DatosEnajenanteCopSC.
type DatosEnajenanteCopSC struct {
	Nombre          string `json:"Nombre,omitempty"`
	ApellidoPaterno string `json:"ApellidoPaterno,omitempty"`
	RFC             string `json:"RFC,omitempty"`
	CURP            string `json:"CURP,omitempty"`
	Porcentaje      string `json:"Porcentaje,omitempty"`
}
