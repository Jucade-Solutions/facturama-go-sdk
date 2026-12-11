package facturama

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// CfdiService creates, queries, cancels and sends CFDIs of the API Web (C# CfdiService).
type CfdiService struct {
	crudService[models.Cfdi, models.ResponseCfdi]
}

func newCfdiService(c *httpClient) *CfdiService {
	return &CfdiService{crudService: crudService[models.Cfdi, models.ResponseCfdi]{c: c, uri: ""}}
}

// CfdiFilter filters the CFDIs of an advanced search (C# CfdiService.List with
// its many optional parameters). Zero values are sent as empty parameters, as the .NET SDK does.
type CfdiFilter struct {
	FolioStart    *int
	FolioEnd      *int
	RFC           string
	TaxEntityName string
	DateStart     string
	DateEnd       string
	IDBranch      string
	Serie         string
	// Status defaults to CfdiStatusAll.
	Status CfdiStatus
	// Type defaults to InvoiceTypeIssued.
	Type          InvoiceType
	OrderNumber   string
	InvoiceType   string
	PaymentMethod string
	RFCIssuer     string
	Page          int
}

// Create creates a CFDI 2.2 (obsolete, POST 2/cfdis). Use Create3 instead.
//
// Deprecated: use Create3.
func (s *CfdiService) Create(obj *models.Cfdi) (*models.ResponseCfdi, error) {
	return s.post(obj, "2/cfdis")
}

// Create3 creates a CFDI 4.0 (POST 3/cfdis).
func (s *CfdiService) Create3(obj *models.Cfdi) (*models.ResponseCfdi, error) {
	return s.post(obj, "3/cfdis")
}

// Cancel cancels an issued CFDI. motive defaults to "02" and uuidReplacement is the UUID of
// the CFDI that replaces it (required for motive "01").
func (s *CfdiService) Cancel(id, motive, uuidReplacement string) (*models.CancelationStatus, error) {
	return s.CancelWithType(id, InvoiceTypeIssued, motive, uuidReplacement)
}

// CancelWithType cancels a CFDI of the given type (issued, received or payroll).
// This is the operation exposed by the Ruby SDK (remove(id, type, motive, uuidReplacement)).
func (s *CfdiService) CancelWithType(id string, invoiceType InvoiceType, motive, uuidReplacement string) (*models.CancelationStatus, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	if motive == "" {
		motive = "02"
	}
	q := url.Values{
		"type":            {strings.ToLower(invoiceTypeOrDefault(invoiceType))},
		"motive":          {motive},
		"uuidReplacement": {uuidReplacement},
	}
	return call[*models.CancelationStatus](s.c, http.MethodDelete, "cfdi/"+url.PathEscape(id), q, nil)
}

// Remove cancels a CFDI 3.3 (obsolete, use Cancel) and returns the CFDI.
//
// Deprecated: use Cancel.
func (s *CfdiService) Remove(id string) (*models.ResponseCfdi, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	if _, err := s.c.do(http.MethodDelete, "cfdi/"+url.PathEscape(id), url.Values{"type": {"issued"}}, nil); err != nil {
		return nil, err
	}
	return s.Retrieve(id, InvoiceTypeIssued)
}

// Retrieve returns a CFDI. The zero InvoiceType means Issued.
func (s *CfdiService) Retrieve(id string, invoiceType InvoiceType) (*models.ResponseCfdi, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	return call[*models.ResponseCfdi](s.c, http.MethodGet, "cfdi/"+url.PathEscape(id),
		url.Values{"type": {invoiceTypeOrDefault(invoiceType)}}, nil)
}

// ListByKeyword searches CFDIs by keyword. Zero values mean Active status and Issued type.
func (s *CfdiService) ListByKeyword(keyword string, status CfdiStatus, invoiceType InvoiceType) ([]*models.CfdiSearchResults, error) {
	q := url.Values{
		"type":    {invoiceTypeOrDefault(invoiceType)},
		"keyword": {keyword},
		"status":  {statusOrDefault(status, CfdiStatusActive)},
	}
	return call[[]*models.CfdiSearchResults](s.c, http.MethodGet, "Cfdi", q, nil)
}

// ListFiltered searches CFDIs with an advanced filter (C# CfdiService.List(...)).
func (s *CfdiService) ListFiltered(f CfdiFilter) ([]*models.CfdiSearchResults, error) {
	q := url.Values{
		"type":          {invoiceTypeOrDefault(f.Type)},
		"status":        {statusOrDefault(f.Status, CfdiStatusAll)},
		"folioStart":    {optInt(f.FolioStart)},
		"folioEnd":      {optInt(f.FolioEnd)},
		"rfc":           {f.RFC},
		"taxEntityName": {f.TaxEntityName},
		"dateStart":     {f.DateStart},
		"dateEnd":       {f.DateEnd},
		"idBranch":      {f.IDBranch},
		"serie":         {f.Serie},
		"OrderNumber":   {f.OrderNumber},
		"invoiceType":   {f.InvoiceType},
		"paymentMethod": {f.PaymentMethod},
		"rfcIssuer":     {f.RFCIssuer},
		"page":          {fmt.Sprint(f.Page)},
	}
	return call[[]*models.CfdiSearchResults](s.c, http.MethodGet, "Cfdi", q, nil)
}

// GetFile downloads a CFDI as a base64 document (xml, pdf or html). The zero InvoiceType means Issued.
func (s *CfdiService) GetFile(id string, format FileFormat, invoiceType InvoiceType) (*models.InvoiceFile, error) {
	path := fmt.Sprintf("cfdi/%s/%s/%s", format.path(), invoiceTypeOrDefault(invoiceType), url.PathEscape(id))
	return call[*models.InvoiceFile](s.c, http.MethodGet, path, nil, nil)
}

// GetAcuse returns the acknowledgement (acuse) of a CFDI in the given format.
func (s *CfdiService) GetAcuse(id string, format FileFormat, invoiceType InvoiceType) (*models.Acuse, error) {
	path := fmt.Sprintf("acuse/%s/%s/%s", format.path(), invoiceTypeOrDefault(invoiceType), url.PathEscape(id))
	return call[*models.Acuse](s.c, http.MethodGet, path, nil, nil)
}

// SavePDF downloads a CFDI as PDF and writes it to filePath.
func (s *CfdiService) SavePDF(filePath, id string, invoiceType InvoiceType) error {
	return s.saveFile(filePath, id, FormatPDF, invoiceType)
}

// SaveXML downloads a CFDI as XML and writes it to filePath.
func (s *CfdiService) SaveXML(filePath, id string, invoiceType InvoiceType) error {
	return s.saveFile(filePath, id, FormatXML, invoiceType)
}

// SaveHTML downloads a CFDI as HTML and writes it to filePath.
func (s *CfdiService) SaveHTML(filePath, id string, invoiceType InvoiceType) error {
	return s.saveFile(filePath, id, FormatHTML, invoiceType)
}

func (s *CfdiService) saveFile(filePath, id string, format FileFormat, invoiceType InvoiceType) error {
	f, err := s.GetFile(id, format, invoiceType)
	if err != nil {
		return err
	}
	return saveBase64File(filePath, f.Content)
}

// SendByMail sends a CFDI by e-mail. subject is optional. It returns true when the API reports success.
func (s *CfdiService) SendByMail(id, email, subject string, invoiceType InvoiceType) (bool, error) {
	q := url.Values{
		"cfdiType": {invoiceTypeOrDefault(invoiceType)},
		"cfdiId":   {id},
		"email":    {email},
		"subject":  {subject},
	}
	res, err := call[models.ResponseMailViewModel](s.c, http.MethodPost, "Cfdi", q, nil)
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

// Upload uploads a received CFDI (XML encoded in base64) to the fiscal entity that makes the call.
func (s *CfdiService) Upload(cfdiXMLBase64 string) (bool, error) {
	file := &models.InvoiceFile{
		Content:         cfdiXMLBase64,
		ContentEncoding: "base64",
		ContentType:     "xml",
		ContentLength:   int64(len(cfdiXMLBase64)),
	}
	res, err := call[models.ResponseMailViewModel](s.c, http.MethodPost, "upload/cfdi", nil, file)
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

func (s *CfdiService) post(obj *models.Cfdi, path string) (*models.ResponseCfdi, error) {
	if obj == nil {
		return nil, errNilArg("obj")
	}
	return call[*models.ResponseCfdi](s.c, http.MethodPost, path, nil, obj)
}
