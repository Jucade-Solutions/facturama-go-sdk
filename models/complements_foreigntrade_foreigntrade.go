// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ForeignTrade corresponds to the C# class ForeignTrade.
type ForeignTrade struct {
	Issuer                  *ForeignTradeIssuer   `json:"Issuer,omitempty"`
	Receiver                *ForeignTradeReceiver `json:"Receiver,omitempty"`
	Owner                   []*Owner              `json:"Owner,omitempty"`
	Recipient               []*Recipient          `json:"Recipient,omitempty"`
	ReasonForTrasnfer       string                `json:"ReasonForTrasnfer,omitempty"`
	Commodity               []*Commodity          `json:"Commodity,omitempty"`
	RequestCode             string                `json:"RequestCode,omitempty"`
	OriginCertificate       *bool                 `json:"OriginCertificate,omitempty"`
	OriginCertificateNumber string                `json:"OriginCertificateNumber,omitempty"`
	ReliableExporterNumber  string                `json:"ReliableExporterNumber,omitempty"`
	Incoterm                string                `json:"Incoterm,omitempty"`
	Observations            string                `json:"Observations,omitempty"`
	ExchangeRateUSD         *float64              `json:"ExchangeRateUSD,omitempty"`
	TotalUSD                *float64              `json:"TotalUSD,omitempty"`
}
