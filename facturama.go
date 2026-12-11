// Package facturama is a Go client for the Facturama API (https://facturama.mx).
//
// It is a port of the official Facturama .NET SDK and exposes the same
// functionality: CFDI 4.0 creation, retrieval, cancellation, PDF/XML/HTML
// download and e-mail delivery; receipt (Carta Porte, Payroll, Donatarias,
// etc.) complements; catalogs; clients, products, branch offices, series,
// fiscal entity and CSD management; retentions (Retenciones); charges and the
// Facturama store; plus the API Multiemisor (CFDI Lite and CSD management).
//
// Basic usage:
//
//	api := facturama.New("user", "password")           // sandbox by default
//	api = facturama.New("user", "password", facturama.WithProduction())
//
//	cfdi, err := api.Cfdis.Create3(&models.Cfdi{ /* ... */ })
package facturama

import (
	"net/http"
	"strings"
	"time"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// Base URLs of the Facturama API.
const (
	SandboxURL    = "https://apisandbox.facturama.mx/"
	ProductionURL = "https://api.facturama.mx/"
)

// API is the entry point to the Facturama Web API (single issuer: the owner of
// the account, whose fiscal profile is configured in the platform).
type API struct {
	// Clients manages the receivers of invoices (client/).
	Clients *ClientService
	// Cfdis creates, queries, cancels and sends CFDIs (cfdi).
	Cfdis *CfdiService
	// Retention creates, queries, cancels and sends retentions (retenciones).
	Retention *RetentionService
	// Products manages the product and service catalog of the account (product/).
	Products *ProductService
	// BranchOffices manages the branch offices of the account (branchoffice/).
	BranchOffices *BranchOfficeService
	// Profile retrieves the account profile.
	Profile *ProfileService
	// TaxEntities manages the fiscal entity, logo and CSD of the account.
	TaxEntities *TaxEntityService
	// Series manages the invoice series of each branch office (serie/).
	Series *SerieService
	// Catalogs exposes the SAT catalogs (catalogs/).
	Catalogs *CatalogService
	// Store lists the products offered in the Facturama store.
	Store *StoreService
	// Charges manages charges (cobros) and their receipts (charges/).
	Charges *ChargeService
	// Customer validates customer tax data (api/customers/validate).
	Customer *CustomersService
}

// New creates a client for the Facturama Web API. It targets the sandbox
// environment unless WithProduction or WithBaseURL is given.
func New(user, password string, opts ...Option) *API {
	c := newHTTPClient(user, password, opts...)
	return &API{
		Clients:       newClientService(c),
		Cfdis:         newCfdiService(c),
		Retention:     newRetentionService(c),
		Products:      newProductService(c),
		BranchOffices: newBranchOfficeService(c),
		Profile:       &ProfileService{c: c},
		TaxEntities:   &TaxEntityService{c: c},
		Series:        &SerieService{c: c},
		Catalogs:      &CatalogService{c: c},
		Store:         &StoreService{c: c},
		Charges:       &ChargeService{c: c},
		Customer:      &CustomersService{c: c},
	}
}

// Multiemisor is the client for the Facturama API Multiemisor (several issuers
// per account). Operations made through it are not reflected in the web
// platform.
type Multiemisor struct {
	// Catalogs exposes the SAT catalogs (catalogs/).
	Catalogs *CatalogService
	// Csds manages the digital seals (CSD) of each issuer (api-lite/csds/).
	Csds *CsdService
	// Cfdis creates, queries, cancels and sends CFDI Lite documents (api-lite/).
	Cfdis *CfdiLiteService
}

// NewMultiemisor creates a client for the Facturama API Multiemisor.
func NewMultiemisor(user, password string, opts ...Option) *Multiemisor {
	c := newHTTPClient(user, password, opts...)
	return &Multiemisor{
		Catalogs: &CatalogService{c: c},
		Csds:     newCsdService(c),
		Cfdis:    newCfdiLiteService(c),
	}
}

// Option configures a client created with New or NewMultiemisor.
type Option func(*clientOptions)

type clientOptions struct {
	baseURL    string
	production bool
	httpClient *http.Client
	timeout    time.Duration
}

// WithProduction points the client to the production environment
// (https://api.facturama.mx/). The default is the sandbox.
func WithProduction() Option {
	return func(o *clientOptions) { o.production = true }
}

// WithBaseURL points the client to a custom base URL.
func WithBaseURL(url string) Option {
	return func(o *clientOptions) { o.baseURL = url }
}

// WithHTTPClient uses the given *http.Client (for proxies, custom transports
// or tests). The client's Timeout is kept as provided.
func WithHTTPClient(hc *http.Client) Option {
	return func(o *clientOptions) { o.httpClient = hc }
}

// WithTimeout sets the request timeout of the default HTTP client
// (100 seconds, the same default as RestSharp). It has no effect when
// WithHTTPClient is used.
func WithTimeout(d time.Duration) Option {
	return func(o *clientOptions) { o.timeout = d }
}

func newHTTPClient(user, password string, opts ...Option) *httpClient {
	o := clientOptions{timeout: defaultTimeout}
	for _, opt := range opts {
		opt(&o)
	}
	base := SandboxURL
	if o.production {
		base = ProductionURL
	}
	if o.baseURL != "" {
		base = o.baseURL
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	hc := o.httpClient
	if hc == nil {
		hc = &http.Client{Timeout: o.timeout}
	}
	return &httpClient{baseURL: base, user: user, password: password, http: hc}
}

// Model aliases so that callers can rely on the package name alone.
type (
	// Cfdi is a CFDI request (creation payload).
	Cfdi = models.Cfdi
	// CfdiMulti is a CFDI Lite request (API Multiemisor).
	CfdiMulti = models.CfdiMulti
)
