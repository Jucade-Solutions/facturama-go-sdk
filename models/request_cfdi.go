// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// CfdiType corresponds to the C# enum CfdiType.
type CfdiType string

const (
	CfdiTypeIngreso  CfdiType = "I"
	CfdiTypeEgreso   CfdiType = "E"
	CfdiTypeTraslado CfdiType = "T"
	CfdiTypePago     CfdiType = "P"
	CfdiTypeNomina   CfdiType = "N"
)

// Cfdi corresponds to the C# class Cfdi.
type Cfdi struct {
	Folio                string             `json:"Folio,omitempty"`
	NameId               string             `json:"NameId,omitempty"`
	Date                 *datetime.Local    `json:"Date,omitempty"`
	Serie                string             `json:"Serie,omitempty"`
	PaymentAccountNumber string             `json:"PaymentAccountNumber,omitempty"`
	CurrencyExchangeRate *float64           `json:"CurrencyExchangeRate,omitempty"`
	Currency             string             `json:"Currency,omitempty"`
	ExpeditionPlace      string             `json:"ExpeditionPlace,omitempty"`
	PaymentConditions    string             `json:"PaymentConditions,omitempty"`
	Relations            *CfdiRelations     `json:"Relations,omitempty"`
	CfdiType             CfdiType           `json:"CfdiType"`
	PaymentForm          string             `json:"PaymentForm,omitempty"`
	PaymentMethod        string             `json:"PaymentMethod,omitempty"`
	Exportation          string             `json:"Exportation,omitempty"`
	GlobalInformation    *GlobalInformation `json:"GlobalInformation,omitempty"`
	Receiver             *Receiver          `json:"Receiver,omitempty"`
	Items                []*Item            `json:"Items,omitempty"`
	Observations         string             `json:"Observations,omitempty"`
	OrderNumber          string             `json:"OrderNumber,omitempty"`
	PaymentBankName      string             `json:"PaymentBankName,omitempty"`
	Complement           *Complement        `json:"Complemento,omitempty"`
}
