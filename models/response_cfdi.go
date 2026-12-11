// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ResponseCfdi corresponds to the C# class Cfdi.
type ResponseCfdi struct {
	Id                   string              `json:"Id,omitempty"`
	CfdiType             string              `json:"CfdiType,omitempty"`
	Serie                string              `json:"Serie,omitempty"`
	Folio                string              `json:"Folio,omitempty"`
	Date                 string              `json:"Date,omitempty"`
	CertNumber           string              `json:"CertNumber,omitempty"`
	PaymentTerms         string              `json:"PaymentTerms,omitempty"`
	PaymentConditions    string              `json:"PaymentConditions,omitempty"`
	PaymentMethod        string              `json:"PaymentMethod,omitempty"`
	PaymentAccountNumber string              `json:"PaymentAccountNumber,omitempty"`
	ExpeditionPlace      string              `json:"ExpeditionPlace,omitempty"`
	ExchangeRate         float64             `json:"ExchangeRate"`
	Currency             string              `json:"Currency,omitempty"`
	Subtotal             float64             `json:"Subtotal"`
	Discount             float64             `json:"Discount"`
	Total                float64             `json:"Total"`
	Observations         string              `json:"Observations,omitempty"`
	Issuer               *ResponseIssuer     `json:"Issuer,omitempty"`
	Receiver             *ResponseReceiver   `json:"Receiver,omitempty"`
	Items                []*ResponseItem     `json:"Items,omitempty"`
	Taxes                []*ResponseTax      `json:"Taxes,omitempty"`
	Complement           *ResponseComplement `json:"Complement,omitempty"`
	SendMail             bool                `json:"SendMail"`
	Status               string              `json:"Status,omitempty"`
	OriginalString       string              `json:"OriginalString,omitempty"`
	XmlBase64            string              `json:"XmlBase64,omitempty"`
	TaxStamp             *TaxStamp           `json:"TaxStamp,omitempty"`
}

// ResponseComplement corresponds to the C# class Complement.
type ResponseComplement struct {
	TaxStamp *TaxStamp `json:"TaxStamp,omitempty"`
}

// TaxStamp corresponds to the C# class TaxStamp.
type TaxStamp struct {
	Uuid             string `json:"Uuid,omitempty"`
	Date             string `json:"Date,omitempty"`
	CfdiSign         string `json:"CfdiSign,omitempty"`
	SatCertNumber    string `json:"SatCertNumber,omitempty"`
	SatSign          string `json:"SatSign,omitempty"`
	RfcProvCertif    string `json:"RfcProvCertif,omitempty"`
	AutNumProvCertif string `json:"AutNumProvCertif,omitempty"`
}

// ResponseIssuer corresponds to the C# class Issuer.
type ResponseIssuer struct {
	FiscalRegime  string   `json:"FiscalRegime,omitempty"`
	ComercialName string   `json:"ComercialName,omitempty"`
	Rfc           string   `json:"Rfc,omitempty"`
	TaxName       string   `json:"TaxName,omitempty"`
	Email         string   `json:"Email,omitempty"`
	Phone         string   `json:"Phone,omitempty"`
	TaxAddress    *Address `json:"TaxAddress,omitempty"`
	IssuedIn      *Address `json:"IssuedIn,omitempty"`
	UrlLogo       string   `json:"UrlLogo,omitempty"`
}

// ResponseItem corresponds to the C# class Item.
type ResponseItem struct {
	Quantity             float64         `json:"Quantity"`
	Unit                 string          `json:"Unit,omitempty"`
	Description          string          `json:"Description,omitempty"`
	UnitValue            float64         `json:"UnitValue"`
	Total                float64         `json:"Total"`
	IdentificationNumber string          `json:"IdentificationNumber,omitempty"`
	Complement           *ItemComplement `json:"Complement,omitempty"`
}

// ResponseReceiver corresponds to the C# class Receiver.
type ResponseReceiver struct {
	Address *Address `json:"Address,omitempty"`
	Rfc     string   `json:"Rfc,omitempty"`
	Name    string   `json:"Name,omitempty"`
	Email   string   `json:"Email,omitempty"`
}

// ResponseTax corresponds to the C# class Tax.
type ResponseTax struct {
	Total float64 `json:"Total"`
	Name  string  `json:"Name,omitempty"`
	Rate  float64 `json:"Rate"`
	Type  string  `json:"Type,omitempty"`
}
