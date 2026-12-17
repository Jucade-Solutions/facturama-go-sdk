package facturama

import (
	"net/http"
	"net/url"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// CatalogService exposes the SAT catalogs (C# CatalogService). Catalogs used by
// the API Multiemisor are exposed on Multiemisor.Catalogs.
type CatalogService struct {
	c *httpClient
}

func catalogList[T any](s *CatalogService, path string, q url.Values) ([]*T, error) {
	return call[[]*T](s.c, http.MethodGet, "catalogs/"+path, q, nil)
}

// Units searches product/service units (ClaveUnidad) by keyword.
func (s *CatalogService) Units(keyword string) ([]*models.ProductOrServiceCatalog, error) {
	return catalogList[models.ProductOrServiceCatalog](s, "Units", catalogQuery(keyword))
}

// ProductsOrServices searches product/service keys (ClaveProdServ) by keyword.
func (s *CatalogService) ProductsOrServices(keyword string) ([]*models.ProductOrServiceCatalog, error) {
	return catalogList[models.ProductOrServiceCatalog](s, "ProductsOrServices", catalogQuery(keyword))
}

// PostalCodes searches postal codes by keyword.
func (s *CatalogService) PostalCodes(keyword string) ([]*models.PostalCodeCatalog, error) {
	return catalogList[models.PostalCodeCatalog](s, "PostalCodes", catalogQuery(keyword))
}

// NameIDs returns the catalog of name ids.
func (s *CatalogService) NameIDs() ([]*models.CatalogViewModel, error) {
	return catalogList[models.CatalogViewModel](s, "NameIds", nil)
}

// Currencies returns the currency catalog.
func (s *CatalogService) Currencies() ([]*models.CurrencyCatalog, error) {
	return catalogList[models.CurrencyCatalog](s, "Currencies", nil)
}

// PaymentForms returns the payment forms catalog (FormaPago).
func (s *CatalogService) PaymentForms() ([]*models.CatalogViewModel, error) {
	return catalogList[models.CatalogViewModel](s, "paymentforms", nil)
}

// PaymentMethods returns the payment methods catalog (MetodoPago).
func (s *CatalogService) PaymentMethods() ([]*models.CatalogViewModel, error) {
	return catalogList[models.CatalogViewModel](s, "paymentmethods", nil)
}

// CfdiUses returns the CFDI uses (UsoCFDI) available for the given RFC.
func (s *CatalogService) CfdiUses(rfc string) ([]*models.UseCfdiCatalog, error) {
	return catalogList[models.UseCfdiCatalog](s, "CfdiUses", catalogQuery(rfc))
}

// FiscalRegimens returns the fiscal regimes catalog (RegimenFiscal), with whether
// each regime applies to personas físicas (Natural) and morales (Moral).
func (s *CatalogService) FiscalRegimens() ([]*models.FiscalRegimenCatalog, error) {
	return catalogList[models.FiscalRegimenCatalog](s, "FiscalRegimens", nil)
}

// CfdiTypes returns the CFDI types catalog (TipoDeComprobante).
func (s *CatalogService) CfdiTypes() ([]*models.CfdiTypesCatalog, error) {
	return catalogList[models.CfdiTypesCatalog](s, "CfdiTypes", nil)
}

// RelationTypes returns the CFDI relation types catalog (TipoRelacion).
func (s *CatalogService) RelationTypes() ([]*models.RelationTypesCatalog, error) {
	return catalogList[models.RelationTypesCatalog](s, "RelationTypes", nil)
}

// Countries returns the countries catalog.
func (s *CatalogService) Countries() ([]*models.CountriesCatalog, error) {
	return catalogList[models.CountriesCatalog](s, "Countries", nil)
}

// Banks returns the banks catalog for payroll (CatalogoBancos).
func (s *CatalogService) Banks() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "banks", nil)
}

// OriginSources returns the payroll origin sources catalog (OrigenRecurso).
func (s *CatalogService) OriginSources() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "originsources", nil)
}

// PaymentFrequencies returns the payroll payment frequencies catalog (PeriodicidadPago).
func (s *CatalogService) PaymentFrequencies() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "paymentfrequencies", nil)
}

// ContractTypes returns the payroll contract types catalog (TipoContrato).
func (s *CatalogService) ContractTypes() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "contracttypes", nil)
}

// ExtraHours returns the payroll extra hours catalog (TipoHoras).
func (s *CatalogService) ExtraHours() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "extrahours", nil)
}

// Incapacities returns the payroll incapacity types catalog (TipoIncapacidad).
func (s *CatalogService) Incapacities() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "incapacities", nil)
}

// TypesOfJourney returns the payroll journey types catalog (TipoJornada).
// The .NET SDK name is TypesOfJourne.
func (s *CatalogService) TypesOfJourney() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "typesofjourne", nil)
}

// OtherPayment returns the payroll other payment types catalog (TipoOtroPago).
func (s *CatalogService) OtherPayment() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "otherpayment", nil)
}

// Perceptions returns the payroll perception types catalog (TipoPercepcion).
func (s *CatalogService) Perceptions() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "perceptions", nil)
}

// RegimenTypes returns the payroll regime types catalog (TipoRegimen).
func (s *CatalogService) RegimenTypes() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "regimentypes", nil)
}

// PositionRisks returns the payroll occupational risk catalog (RiesgoPuesto).
func (s *CatalogService) PositionRisks() ([]*models.PayRollCatalog, error) {
	return catalogList[models.PayRollCatalog](s, "positionrisks", nil)
}
