package facturama

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// CfdiLiteService creates, queries, cancels and sends CFDI Lite documents of the
// API Multiemisor (C# CfdiLiteService).
type CfdiLiteService struct {
	crudService[models.CfdiMulti, models.ResponseCfdi]
}

func newCfdiLiteService(c *httpClient) *CfdiLiteService {
	return &CfdiLiteService{crudService: crudService[models.CfdiMulti, models.ResponseCfdi]{c: c, uri: ""}}
}

// CfdiLiteFilter filters CFDI Lite documents in an advanced search.
type CfdiLiteFilter struct {
	FolioStart *int
	FolioEnd   *int
	// RFCReceiver is the RFC of the receiver (C# rfcReceiver, sent as "rfc").
	RFCReceiver   string
	TaxEntityName string
	DateStart     string
	DateEnd       string
	Serie         string
	// Status defaults to CfdiStatusAll.
	Status    CfdiStatus
	RFCIssuer string
	Page      int
}

// Create creates a CFDI Lite 2.2 (obsolete, POST api-lite/2/cfdis).
//
// Deprecated: use Create3.
func (s *CfdiLiteService) Create(obj *models.CfdiMulti) (*models.ResponseCfdi, error) {
	return s.post(obj, "api-lite/2/cfdis")
}

// Create3 creates a CFDI Lite 3.3 (POST api-lite/3/cfdis).
func (s *CfdiLiteService) Create3(obj *models.CfdiMulti) (*models.ResponseCfdi, error) {
	return s.post(obj, "api-lite/3/cfdis")
}

// Create4 creates a CFDI Lite 4.0 (POST api-lite/4/cfdis).
func (s *CfdiLiteService) Create4(obj *models.CfdiMulti) (*models.ResponseCfdi, error) {
	return s.post(obj, "api-lite/4/cfdis")
}

// Cancel cancels a CFDI Lite. motive defaults to "02".
func (s *CfdiLiteService) Cancel(id, motive, uuidReplacement string) (*models.CancelationStatusMulti, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	if motive == "" {
		motive = "02"
	}
	q := url.Values{"motive": {motive}, "uuidReplacement": {uuidReplacement}}
	return call[*models.CancelationStatusMulti](s.c, http.MethodDelete, "api-lite/cfdis/"+url.PathEscape(id), q, nil)
}

// Remove deletes a CFDI Lite (obsolete, use Cancel) and returns it.
//
// Deprecated: use Cancel.
func (s *CfdiLiteService) Remove(id string) (*models.ResponseCfdi, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	if _, err := s.c.do(http.MethodDelete, "api-lite/cfdis/"+url.PathEscape(id), nil, nil); err != nil {
		return nil, err
	}
	return s.Retrieve(id)
}

// Retrieve returns a CFDI Lite by id.
func (s *CfdiLiteService) Retrieve(id string) (*models.ResponseCfdi, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	return call[*models.ResponseCfdi](s.c, http.MethodGet, "cfdi/"+url.PathEscape(id),
		url.Values{"type": {"issuedLite"}}, nil)
}

// ListByKeyword searches CFDI Lite documents by keyword. Zero status means Active.
func (s *CfdiLiteService) ListByKeyword(keyword string, status CfdiStatus) ([]*models.CfdiSearchResults, error) {
	q := url.Values{
		"type":    {"issuedLite"},
		"keyword": {keyword},
		"status":  {statusOrDefault(status, CfdiStatusActive)},
	}
	return call[[]*models.CfdiSearchResults](s.c, http.MethodGet, "Cfdi", q, nil)
}

// ListFiltered searches CFDI Lite documents with an advanced filter.
func (s *CfdiLiteService) ListFiltered(f CfdiLiteFilter) ([]*models.CfdiSearchResults, error) {
	q := url.Values{
		"type":          {"issuedLite"},
		"status":        {statusOrDefault(f.Status, CfdiStatusAll)},
		"folioStart":    {optInt(f.FolioStart)},
		"folioEnd":      {optInt(f.FolioEnd)},
		"rfc":           {f.RFCReceiver},
		"taxEntityName": {f.TaxEntityName},
		"dateStart":     {f.DateStart},
		"dateEnd":       {f.DateEnd},
		"serie":         {f.Serie},
		"rfcIssuer":     {f.RFCIssuer},
		"page":          {fmt.Sprint(f.Page)},
	}
	return call[[]*models.CfdiSearchResults](s.c, http.MethodGet, "Cfdi", q, nil)
}

// GetFile downloads a CFDI Lite as a base64 document (xml, pdf or html).
func (s *CfdiLiteService) GetFile(id string, format FileFormat) (*models.InvoiceFile, error) {
	path := fmt.Sprintf("cfdi/%s/issuedLite/%s", format.path(), url.PathEscape(id))
	return call[*models.InvoiceFile](s.c, http.MethodGet, path, nil, nil)
}

// GetAcuse returns the acknowledgement of a CFDI Lite in the given format.
func (s *CfdiLiteService) GetAcuse(id string, format FileFormat) (*models.Acuse, error) {
	path := fmt.Sprintf("acuse/%s/issuedLite/%s", format.path(), url.PathEscape(id))
	return call[*models.Acuse](s.c, http.MethodGet, path, nil, nil)
}

// SavePDF downloads a CFDI Lite as PDF and writes it to filePath.
func (s *CfdiLiteService) SavePDF(filePath, id string) error {
	return s.saveFile(filePath, id, FormatPDF)
}

// SaveXML downloads a CFDI Lite as XML and writes it to filePath.
func (s *CfdiLiteService) SaveXML(filePath, id string) error {
	return s.saveFile(filePath, id, FormatXML)
}

// SaveHTML downloads a CFDI Lite as HTML and writes it to filePath.
func (s *CfdiLiteService) SaveHTML(filePath, id string) error {
	return s.saveFile(filePath, id, FormatHTML)
}

func (s *CfdiLiteService) saveFile(filePath, id string, format FileFormat) error {
	f, err := s.GetFile(id, format)
	if err != nil {
		return err
	}
	return saveBase64File(filePath, f.Content)
}

// SendByMail sends a CFDI Lite by e-mail. It returns true when the API reports success.
func (s *CfdiLiteService) SendByMail(id, email, subject, comments, issuerEmail string) (bool, error) {
	q := url.Values{
		"cfdiType":    {"issuedLite"},
		"cfdiId":      {id},
		"email":       {email},
		"subject":     {subject},
		"comments":    {comments},
		"issuerEmail": {issuerEmail},
	}
	res, err := call[models.ResponseMailViewModel](s.c, http.MethodPost, "Cfdi", q, nil)
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

func (s *CfdiLiteService) post(obj *models.CfdiMulti, path string) (*models.ResponseCfdi, error) {
	if obj == nil {
		return nil, errNilArg("obj")
	}
	return call[*models.ResponseCfdi](s.c, http.MethodPost, path, nil, obj)
}
