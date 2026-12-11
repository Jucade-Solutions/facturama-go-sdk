package facturama

// FileFormat is the format of a document that can be downloaded.
type FileFormat string

// Document formats.
const (
	FormatXML  FileFormat = "xml"
	FormatPDF  FileFormat = "pdf"
	FormatHTML FileFormat = "html"
)

// InvoiceType is the kind of CFDI to query. The zero value means Issued.
type InvoiceType string

// Invoice types.
const (
	InvoiceTypeIssued   InvoiceType = "Issued"
	InvoiceTypeReceived InvoiceType = "Received"
	InvoiceTypePayroll  InvoiceType = "Payroll"
)

// CfdiStatus filters CFDIs by status. The zero value means "all" for the
// advanced filter and "Active" for keyword searches, as in the .NET SDK.
type CfdiStatus string

// CFDI statuses.
const (
	CfdiStatusAll      CfdiStatus = "all"
	CfdiStatusActive   CfdiStatus = "Active"
	CfdiStatusCanceled CfdiStatus = "Canceled"
)

// ProductType selects the products of the Facturama store. The zero value is Web.
type ProductType string

// Store product types.
const (
	ProductTypeContabilidad ProductType = "Contabilidad"
	ProductTypeApi          ProductType = "Api"
	ProductTypeWeb          ProductType = "Web"
)

// ChargeDocumentType selects the document sent for a charge. The zero value is Receipt.
type ChargeDocumentType int

// Charge document types.
const (
	ChargeDocumentReceipt ChargeDocumentType = iota
	ChargeDocumentAccuse
)

func invoiceTypeOrDefault(t InvoiceType) string {
	if t == "" {
		return string(InvoiceTypeIssued)
	}
	return string(t)
}

func statusOrDefault(s CfdiStatus, def CfdiStatus) string {
	if s == "" {
		return string(def)
	}
	return string(s)
}
