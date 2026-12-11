// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Mercancia corresponds to the C# class Mercancia.
type Mercancia struct {
	BienesTransp                       string                   `json:"BienesTransp,omitempty"`
	ClaveSTCC                          string                   `json:"ClaveSTCC,omitempty"`
	Descripcion                        string                   `json:"Descripcion,omitempty"`
	Cantidad                           float64                  `json:"Cantidad"`
	ClaveUnidad                        string                   `json:"ClaveUnidad,omitempty"`
	Unidad                             string                   `json:"Unidad,omitempty"`
	Dimensiones                        string                   `json:"Dimensiones,omitempty"`
	MaterialPeligroso                  string                   `json:"MaterialPeligroso,omitempty"`
	CveMaterialPeligroso               string                   `json:"CveMaterialPeligroso,omitempty"`
	Embalaje                           string                   `json:"Embalaje,omitempty"`
	DescripEmbalaje                    string                   `json:"DescripEmbalaje,omitempty"`
	SectorCOFEPRIS                     string                   `json:"SectorCOFEPRIS,omitempty"`
	NombreIngredienteActivo            string                   `json:"NombreIngredienteActivo,omitempty"`
	NomQuimico                         string                   `json:"NomQuimico,omitempty"`
	DenominacionGenericaProd           string                   `json:"DenominacionGenericaProd,omitempty"`
	DenominacionDistintivaProd         string                   `json:"DenominacionDistintivaProd,omitempty"`
	Fabricante                         string                   `json:"Fabricante,omitempty"`
	FechaCaducidad                     *datetime.Local          `json:"FechaCaducidad,omitempty"`
	LoteMedicamento                    string                   `json:"LoteMedicamento,omitempty"`
	FormaFarmaceutica                  string                   `json:"FormaFarmaceutica,omitempty"`
	CondicionesEspTransp               string                   `json:"CondicionesEspTransp,omitempty"`
	RegistroSanitarioFolioAutorizacion string                   `json:"RegistroSanitarioFolioAutorizacion,omitempty"`
	PermisoImportacion                 string                   `json:"PermisoImportacion,omitempty"`
	FolioImpoVUCEM                     string                   `json:"FolioImpoVUCEM,omitempty"`
	NumCas                             string                   `json:"NumCAS,omitempty"`
	RazonSocialEmpImp                  string                   `json:"RazonSocialEmpImp,omitempty"`
	NumRegSanPlagCOFEPRIS              string                   `json:"NumRegSanPlagCOFEPRIS,omitempty"`
	DatosFabricante                    string                   `json:"DatosFabricante,omitempty"`
	DatosFormulador                    string                   `json:"DatosFormulador,omitempty"`
	DatosMaquilador                    string                   `json:"DatosMaquilador,omitempty"`
	UsoAutorizado                      string                   `json:"UsoAutorizado,omitempty"`
	PesoEnKg                           float64                  `json:"PesoEnKg"`
	ValorMercancia                     float64                  `json:"ValorMercancia"`
	Moneda                             string                   `json:"Moneda,omitempty"`
	FraccionArancelaria                string                   `json:"FraccionArancelaria,omitempty"`
	UUIDComercioExt                    string                   `json:"UUIDComercioExt,omitempty"`
	TipoMaterial                       string                   `json:"TipoMaterial,omitempty"`
	DescripcionMaterial                string                   `json:"DescripcionMaterial,omitempty"`
	DocumentacionAduanera              []*DocumentacionAduanera `json:"DocumentacionAduanera,omitempty"`
	Pedimentos                         []*Pedimentos            `json:"Pedimentos,omitempty"`
	GuiasIdentificacion                []*GuiasIdentificacion   `json:"GuiasIdentificacion,omitempty"`
	CantidadTransporta                 []*CantidadTransporta    `json:"CantidadTransporta,omitempty"`
	DetalleMercancia                   *DetalleMercancia        `json:"DetalleMercancia,omitempty"`
}
