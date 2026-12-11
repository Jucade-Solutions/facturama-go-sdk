package facturama

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// RetentionService creates, queries, cancels and sends retentions (retenciones)
// of the API Web (C# RetentionService).
type RetentionService struct {
	crudService[models.Retenciones, models.Retenciones]
}

func newRetentionService(c *httpClient) *RetentionService {
	return &RetentionService{crudService: crudService[models.Retenciones, models.Retenciones]{c: c, uri: ""}}
}

// CreateRet creates a retention (POST retenciones).
func (s *RetentionService) CreateRet(obj *models.Retenciones) (*models.Retenciones, error) {
	if obj == nil {
		return nil, errNilArg("obj")
	}
	return call[*models.Retenciones](s.c, http.MethodPost, "retenciones", nil, obj)
}

// CreateRet2 creates a retention with the 2.0 flow (POST 2/retenciones).
func (s *RetentionService) CreateRet2(obj *models.Retenciones) (*models.Retenciones, error) {
	if obj == nil {
		return nil, errNilArg("obj")
	}
	return call[*models.Retenciones](s.c, http.MethodPost, "2/retenciones", nil, obj)
}

// Cancel cancels a retention. motive defaults to "02".
func (s *RetentionService) Cancel(id, motive, uuidReplacement string) (*models.CancelationStatus, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	if motive == "" {
		motive = "02"
	}
	q := url.Values{"type": {"issued"}, "motive": {motive}, "uuidReplacement": {uuidReplacement}}
	return call[*models.CancelationStatus](s.c, http.MethodDelete, "api/retenciones/"+url.PathEscape(id), q, nil)
}

// Retrieve returns a retention by id.
func (s *RetentionService) Retrieve(id string) (*models.Retenciones, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	return call[*models.Retenciones](s.c, http.MethodGet, "retenciones/"+url.PathEscape(id), nil, nil)
}

// ListByKeyword searches retentions by keyword. Zero status means Active.
func (s *RetentionService) ListByKeyword(keyword string, status CfdiStatus) ([]*models.CfdiSearchResults, error) {
	q := url.Values{"keyword": {keyword}, "status": {statusOrDefault(status, CfdiStatusActive)}}
	return call[[]*models.CfdiSearchResults](s.c, http.MethodGet, "Retenciones", q, nil)
}

// GetFile downloads a retention as a base64 document (xml, pdf or html).
func (s *RetentionService) GetFile(id string, format FileFormat) (*models.InvoiceFile, error) {
	path := fmt.Sprintf("retenciones/%s/%s", url.PathEscape(id), format.path())
	return call[*models.InvoiceFile](s.c, http.MethodGet, path, nil, nil)
}

// SavePDF downloads a retention as PDF and writes it to filePath.
func (s *RetentionService) SavePDF(filePath, id string) error {
	return s.saveFile(filePath, id, FormatPDF)
}

// SaveXML downloads a retention as XML and writes it to filePath.
func (s *RetentionService) SaveXML(filePath, id string) error {
	return s.saveFile(filePath, id, FormatXML)
}

// SaveHTML downloads a retention as HTML and writes it to filePath.
func (s *RetentionService) SaveHTML(filePath, id string) error {
	return s.saveFile(filePath, id, FormatHTML)
}

func (s *RetentionService) saveFile(filePath, id string, format FileFormat) error {
	f, err := s.GetFile(id, format)
	if err != nil {
		return err
	}
	return saveBase64File(filePath, f.Content)
}

// SendByMail sends a retention by e-mail. It returns true when the API reports success.
func (s *RetentionService) SendByMail(id, email string) (bool, error) {
	res, err := call[models.ResponseMailViewModel](s.c, http.MethodPost, "retenciones/envia",
		url.Values{"id": {id}, "email": {email}}, nil)
	if err != nil {
		return false, err
	}
	return res.Success, nil
}
