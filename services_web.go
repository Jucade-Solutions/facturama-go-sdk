package facturama

import (
	"net/http"
	"net/url"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// ClientService manages the clients (receivers) of the account (C# ClientService).
type ClientService struct {
	crudService[models.Client, models.Client]
}

func newClientService(c *httpClient) *ClientService {
	return &ClientService{crudService: crudService[models.Client, models.Client]{c: c, uri: "client/"}}
}

// Search returns the clients matching a raw query string (C# ClientService.List2),
// for example "keyword=ACME".
func (s *ClientService) Search(rawQuery string) ([]*models.Client, error) {
	return searchWrapped[models.Client](s.c, "clients", rawQuery)
}

// ProductService manages the products and services of the account (C# ProductService).
type ProductService struct {
	crudService[models.Product, models.Product]
}

func newProductService(c *httpClient) *ProductService {
	return &ProductService{crudService: crudService[models.Product, models.Product]{c: c, uri: "product/"}}
}

// Search returns the products matching a raw query string (C# ProductService.List2),
// for example "keyword=papel".
func (s *ProductService) Search(rawQuery string) ([]*models.Product, error) {
	return searchWrapped[models.Product](s.c, "products", rawQuery)
}

// BranchOfficeService manages the branch offices of the account (C# BranchOfficeService).
type BranchOfficeService struct {
	crudService[models.BranchOffice, models.BranchOffice]
}

func newBranchOfficeService(c *httpClient) *BranchOfficeService {
	return &BranchOfficeService{crudService: crudService[models.BranchOffice, models.BranchOffice]{c: c, uri: "branchoffice/"}}
}

// ProfileService retrieves the profile of the account (C# ProfileService).
type ProfileService struct {
	c *httpClient
}

// Retrieve returns the account profile.
func (s *ProfileService) Retrieve() (*models.Profile, error) {
	return call[*models.Profile](s.c, http.MethodGet, "profile/", nil, nil)
}

// TaxEntityService manages the fiscal entity of the account (C# TaxEntityService).
type TaxEntityService struct {
	c *httpClient
}

// Retrieve returns the fiscal entity (C# TaxEntityService.Retrieve).
func (s *TaxEntityService) Retrieve() (*models.ResponseTaxEntity, error) {
	return call[*models.ResponseTaxEntity](s.c, http.MethodGet, "taxentity/", nil, nil)
}

// Update updates the fiscal entity (C# TaxEntityService.Update).
func (s *TaxEntityService) Update(model *models.TaxEntity) (*models.ResponseTaxEntity, error) {
	if model == nil {
		return nil, errNilArg("model")
	}
	return call[*models.ResponseTaxEntity](s.c, http.MethodPut, "taxentity/", nil, model)
}

// UploadImage uploads the logo of the account (C# TaxEntityService.UploadImage).
// It returns true when the upload succeeds.
func (s *TaxEntityService) UploadImage(img *models.Image) (bool, error) {
	if img == nil {
		return false, errNilArg("img")
	}
	if _, err := s.c.do(http.MethodPut, "taxentity/UploadLogo", nil, img); err != nil {
		return false, err
	}
	return true, nil
}

// UploadCsd uploads a digital seal (CSD) to the fiscal entity (C# TaxEntityService.UploadCsd).
func (s *TaxEntityService) UploadCsd(csd *models.Csd) (*models.UploadCsdResponse, error) {
	if csd == nil {
		return nil, errNilArg("csd")
	}
	return call[*models.UploadCsdResponse](s.c, http.MethodPut, "taxentity/UploadCsd", nil, csd)
}

// SerieService manages the invoice series of each branch office (C# SerieService).
type SerieService struct {
	c *httpClient
}

// Create creates a series in the branch office given by serie.IdBranchOffice.
func (s *SerieService) Create(serie *models.Serie) (*models.Serie, error) {
	if serie == nil {
		return nil, errNilArg("serie")
	}
	return call[*models.Serie](s.c, http.MethodPost, "serie/"+url.PathEscape(serie.IdBranchOffice), nil, serie)
}

// List returns the series of a branch office.
//
// Note: the .NET SDK ignores the branch office id and lists "serie/"; this
// port requests "serie/{idBranchOffice}", the endpoint matching Create.
func (s *SerieService) List(idBranchOffice string) ([]*models.Serie, error) {
	return call[[]*models.Serie](s.c, http.MethodGet, "serie/"+url.PathEscape(idBranchOffice), nil, nil)
}

// Retrieve returns one series of a branch office.
func (s *SerieService) Retrieve(idBranchOffice, serieName string) (*models.Serie, error) {
	return call[*models.Serie](s.c, http.MethodGet, seriePath(idBranchOffice, serieName), nil, nil)
}

// Update updates a series (identified by model.IdBranchOffice and model.Name).
func (s *SerieService) Update(model *models.Serie) (*models.Serie, error) {
	if model == nil {
		return nil, errNilArg("model")
	}
	return call[*models.Serie](s.c, http.MethodPut, seriePath(model.IdBranchOffice, model.Name), nil, model)
}

// Remove deletes a series. As in the .NET SDK, the "branch/name" key is sent in the "id" query parameter.
func (s *SerieService) Remove(idBranchOffice, serieName string) (*models.Serie, error) {
	return call[*models.Serie](s.c, http.MethodDelete, "serie/", url.Values{"id": {idBranchOffice + "/" + serieName}}, nil)
}

func seriePath(branch, name string) string {
	return "serie/" + url.PathEscape(branch) + "/" + url.PathEscape(name)
}

// CsdService manages the digital seals (CSD) of the API Multiemisor (C# CsdService).
type CsdService struct {
	crudService[models.Csd, models.ResponseCsd]
}

func newCsdService(c *httpClient) *CsdService {
	return &CsdService{crudService: crudService[models.Csd, models.ResponseCsd]{c: c, uri: "api-lite/csds/"}}
}

// Update updates the CSD identified by model.Rfc (C# CsdService.Update(model)).
func (s *CsdService) Update(model *models.Csd) (*models.ResponseCsd, error) {
	if model == nil {
		return nil, errNilArg("model")
	}
	return s.UpdateWithID(model, model.Rfc)
}

// UpdateWithID updates the CSD with the given id (C# inherited CrudService.Update(model, id)).
func (s *CsdService) UpdateWithID(model *models.Csd, id string) (*models.ResponseCsd, error) {
	return s.crudService.Update(model, id)
}

// Remove deletes the CSD of the given RFC.
func (s *CsdService) Remove(rfc string) (*models.ResponseCsd, error) {
	if rfc == "" {
		return nil, errEmptyArg("rfc")
	}
	return call[*models.ResponseCsd](s.c, http.MethodDelete, "api-lite/csds/"+url.PathEscape(rfc), nil, nil)
}

// CustomersService validates customer tax data (C# CustomersService).
type CustomersService struct {
	c *httpClient
}

// Validate validates the tax data of a customer.
func (s *CustomersService) Validate(model *models.CustumerValidate) (*models.ResponseCustumerValidate, error) {
	if model == nil {
		return nil, errNilArg("model")
	}
	return call[*models.ResponseCustumerValidate](s.c, http.MethodPost, "api/customers/validate", nil, model)
}

// StoreService lists the products of the Facturama store (C# StoreService).
type StoreService struct {
	c *httpClient
}

// Products returns the store products of a type (default Web).
func (s *StoreService) Products(productType ProductType) ([]*models.Product, error) {
	if productType == "" {
		productType = ProductTypeWeb
	}
	return call[[]*models.Product](s.c, http.MethodGet, "store/products/"+url.PathEscape(string(productType)), nil, nil)
}

// ChargeService manages charges (C# ChargeService).
type ChargeService struct {
	c *httpClient
}

// Preview returns the preview of a charge without creating it.
// The .NET SDK does not send the charge in this request; this port sends it.
func (s *ChargeService) Preview(charge *models.Charge) (*models.Charge, error) {
	if charge == nil {
		return nil, errNilArg("charge")
	}
	return call[*models.Charge](s.c, http.MethodPost, "charges/preview", nil, charge)
}

// Create creates a charge. The .NET SDK does not send the charge in this
// request; this port sends it.
func (s *ChargeService) Create(charge *models.Charge) (*models.Charge, error) {
	if charge == nil {
		return nil, errNilArg("charge")
	}
	return call[*models.Charge](s.c, http.MethodPost, "charges", nil, charge)
}

// List returns all the charges.
func (s *ChargeService) List() ([]*models.Charge, error) {
	return call[[]*models.Charge](s.c, http.MethodGet, "charges", nil, nil)
}

// Retrieve returns a charge by id.
func (s *ChargeService) Retrieve(chargeID string) (*models.Charge, error) {
	return call[*models.Charge](s.c, http.MethodGet, "charges/"+url.PathEscape(chargeID), nil, nil)
}

// SendByMail sends the receipt (default) or the acknowledgement of a charge by e-mail.
func (s *ChargeService) SendByMail(chargeID, email string, docType ChargeDocumentType) (bool, error) {
	doc := "receipts"
	if docType == ChargeDocumentAccuse {
		doc = "acuses"
	}
	res, err := call[models.ResponseMailViewModel](s.c, http.MethodPost, "charges/"+doc,
		url.Values{"chargeId": {chargeID}, "email": {email}}, nil)
	if err != nil {
		return false, err
	}
	return res.Success, nil
}
