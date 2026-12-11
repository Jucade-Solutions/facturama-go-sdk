// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ComplementRelatedDocument corresponds to the C# class RelatedDocument.
type ComplementRelatedDocument struct {
	Uuid                  string           `json:"Uuid,omitempty"`
	Serie                 string           `json:"Serie,omitempty"`
	Folio                 string           `json:"Folio,omitempty"`
	Currency              string           `json:"Currency,omitempty"`
	EquivalenceDocRel     string           `json:"EquivalenceDocRel,omitempty"`
	ExchangeRate          *float64         `json:"ExchangeRate,omitempty"`
	PaymentMethod         string           `json:"PaymentMethod,omitempty"`
	PartialityNumber      int              `json:"PartialityNumber"`
	PreviousBalanceAmount float64          `json:"PreviousBalanceAmount"`
	AmountPaid            float64          `json:"AmountPaid"`
	TaxObject             string           `json:"TaxObject,omitempty"`
	ImpSaldoInsoluto      string           `json:"ImpSaldoInsoluto,omitempty"`
	Taxes                 []*ComplementTax `json:"Taxes,omitempty"`
}

// ComplementTax corresponds to the C# class Tax.
type ComplementTax struct {
	Total       float64 `json:"Total"`
	Name        string  `json:"Name,omitempty"`
	Base        float64 `json:"Base"`
	Rate        float64 `json:"Rate"`
	IsRetention bool    `json:"IsRetention"`
	IsQuota     bool    `json:"IsQuota"`
}

// Payment corresponds to the C# class Payment.
type Payment struct {
	RelatedDocuments              []*ComplementRelatedDocument `json:"RelatedDocuments,omitempty"`
	Taxes                         []*ComplementTax             `json:"Taxes,omitempty"`
	Date                          string                       `json:"Date,omitempty"`
	PaymentForm                   string                       `json:"PaymentForm,omitempty"`
	Currency                      string                       `json:"Currency,omitempty"`
	ExchangeRate                  *float64                     `json:"ExchangeRate,omitempty"`
	Amount                        float64                      `json:"Amount"`
	OperationNumber               string                       `json:"OperationNumber,omitempty"`
	RfcIssuerPayerAccount         string                       `json:"RfcIssuerPayerAccount,omitempty"`
	ForeignAccountNamePayer       string                       `json:"ForeignAccountNamePayer,omitempty"`
	PayerAccount                  string                       `json:"PayerAccount,omitempty"`
	RfcReceiverBeneficiaryAccount string                       `json:"RfcReceiverBeneficiaryAccount,omitempty"`
	BeneficiaryAccount            string                       `json:"BeneficiaryAccount,omitempty"`
}
