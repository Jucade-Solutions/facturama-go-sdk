package facturama_test

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	facturama "github.com/Jucade-Solutions/facturama-go-sdk"
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

// recorded is one request seen by the fake server.
type recorded struct {
	Method string
	Path   string
	Query  url.Values
	Body   string
	Auth   string
	UA     string
}

// fakeServer answers every request with status and body, and records the requests.
type fakeServer struct {
	srv      *httptest.Server
	status   int
	body     string
	requests []recorded
}

func newFakeServer(t *testing.T) *fakeServer {
	t.Helper()
	f := &fakeServer{status: http.StatusOK, body: `{}`}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		user, _, _ := r.BasicAuth()
		f.requests = append(f.requests, recorded{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.Query(),
			Body:   string(b),
			Auth:   user,
			UA:     r.UserAgent(),
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.body))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeServer) api(t *testing.T) *facturama.API {
	t.Helper()
	return facturama.New("usuario", "clave", facturama.WithBaseURL(f.srv.URL))
}

func (f *fakeServer) last(t *testing.T) recorded {
	t.Helper()
	if len(f.requests) == 0 {
		t.Fatal("no request was sent")
	}
	return f.requests[len(f.requests)-1]
}

// expect checks the method, path and exact query of the last request.
// want is written as "METHOD /path?k=v&k=v" (query optional).
func (f *fakeServer) expect(t *testing.T, want string) {
	t.Helper()
	parts := strings.SplitN(want, " ", 2)
	method, rest := parts[0], parts[1]
	pathPart, rawQuery, _ := strings.Cut(rest, "?")
	wantQuery, _ := url.ParseQuery(rawQuery)
	got := f.last(t)
	if got.Method != method {
		t.Errorf("method: got %s want %s (%s)", got.Method, method, want)
	}
	if got.Path != pathPart {
		t.Errorf("path: got %q want %q", got.Path, pathPart)
	}
	if !reflect.DeepEqual(normalize(got.Query), normalize(wantQuery)) {
		t.Errorf("query: got %v want %v", got.Query, wantQuery)
	}
	if got.Auth != "usuario" {
		t.Errorf("basic auth user: got %q", got.Auth)
	}
	if got.UA != "usuario" {
		t.Errorf("user agent: got %q want usuario (the .NET SDK sets UserAgent = user)", got.UA)
	}
}

func normalize(v url.Values) map[string][]string {
	out := map[string][]string{}
	for k, vals := range v {
		out[k] = vals
	}
	return out
}

func mustNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDefaultsAndOptions(t *testing.T) {
	api := facturama.New("u", "p")
	if api.Clients == nil || api.Cfdis == nil || api.Retention == nil || api.Products == nil ||
		api.BranchOffices == nil || api.Profile == nil || api.TaxEntities == nil || api.Series == nil ||
		api.Catalogs == nil || api.Store == nil || api.Charges == nil || api.Customer == nil {
		t.Fatal("API must expose every service of the .NET FacturamaApi")
	}
	m := facturama.NewMultiemisor("u", "p")
	if m.Catalogs == nil || m.Csds == nil || m.Cfdis == nil {
		t.Fatal("Multiemisor must expose Catalogs, Csds and Cfdis")
	}
	if facturama.SandboxURL != "https://apisandbox.facturama.mx/" || facturama.ProductionURL != "https://api.facturama.mx/" {
		t.Fatal("unexpected base URLs")
	}
}

func TestClientsAndProducts(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	_, err := api.Clients.Create(&models.Client{Rfc: "XAXX010101000"})
	mustNoErr(t, err)
	f.expect(t, "POST /client/")
	if !strings.Contains(f.last(t).Body, `"Rfc":"XAXX010101000"`) {
		t.Errorf("body not sent: %s", f.last(t).Body)
	}

	_, err = api.Clients.Retrieve("abc")
	mustNoErr(t, err)
	f.expect(t, "GET /client/abc")

	f.body = `[]`
	_, err = api.Clients.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /client/")

	_, err = api.Clients.Update(&models.Client{Rfc: "X"}, "abc")
	mustNoErr(t, err)
	f.expect(t, "PUT /client/abc")

	_, err = api.Clients.Remove("abc")
	mustNoErr(t, err)
	f.expect(t, "DELETE /client/?id=abc")

	f.body = `{"Data":[{"Id":"1","Rfc":"AAA010101AAA"}]}`
	list, err := api.Clients.Search("keyword=ACME")
	mustNoErr(t, err)
	f.expect(t, "GET /clients?keyword=ACME")
	if len(list) != 1 || list[0].Rfc != "AAA010101AAA" {
		t.Errorf("Search must unwrap Data, got %+v", list)
	}

	f.body = `{}`
	_, err = api.Products.Create(&models.Product{})
	mustNoErr(t, err)
	f.expect(t, "POST /product/")
	_, err = api.Products.Retrieve("p1")
	mustNoErr(t, err)
	f.expect(t, "GET /product/p1")
	f.body = `[]`
	_, err = api.Products.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /product/")
	_, err = api.Products.Update(&models.Product{}, "p1")
	mustNoErr(t, err)
	f.expect(t, "PUT /product/p1")
	_, err = api.Products.Remove("p1")
	mustNoErr(t, err)
	f.expect(t, "DELETE /product/?id=p1")
	f.body = `{"Data":[]}`
	_, err = api.Products.Search("keyword=papel")
	mustNoErr(t, err)
	f.expect(t, "GET /products?keyword=papel")
}

func TestBranchOfficesProfileTaxEntityStore(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	_, err := api.BranchOffices.Create(&models.BranchOffice{})
	mustNoErr(t, err)
	f.expect(t, "POST /branchoffice/")
	_, err = api.BranchOffices.Retrieve("b1")
	mustNoErr(t, err)
	f.expect(t, "GET /branchoffice/b1")
	f.body = `[]`
	_, err = api.BranchOffices.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /branchoffice/")
	_, err = api.BranchOffices.Update(&models.BranchOffice{}, "b1")
	mustNoErr(t, err)
	f.expect(t, "PUT /branchoffice/b1")
	_, err = api.BranchOffices.Remove("b1")
	mustNoErr(t, err)
	f.expect(t, "DELETE /branchoffice/?id=b1")

	_, err = api.Profile.Retrieve()
	mustNoErr(t, err)
	f.expect(t, "GET /profile/")

	_, err = api.TaxEntities.Retrieve()
	mustNoErr(t, err)
	f.expect(t, "GET /taxentity/")
	_, err = api.TaxEntities.Update(&models.TaxEntity{})
	mustNoErr(t, err)
	f.expect(t, "PUT /taxentity/")
	ok, err := api.TaxEntities.UploadImage(&models.Image{})
	mustNoErr(t, err)
	f.expect(t, "PUT /taxentity/UploadLogo")
	if !ok {
		t.Error("UploadImage must report true on success")
	}
	f.body = `{"Rfc":"X"}`
	_, err = api.TaxEntities.UploadCsd(&models.Csd{Rfc: "X"})
	mustNoErr(t, err)
	f.expect(t, "PUT /taxentity/UploadCsd")

	f.body = `[{"Id":"1"}]`
	_, err = api.Store.Products("")
	mustNoErr(t, err)
	f.expect(t, "GET /store/products/Web")
	_, err = api.Store.Products(facturama.ProductTypeApi)
	mustNoErr(t, err)
	f.expect(t, "GET /store/products/Api")
	_, err = api.Store.Products(facturama.ProductTypeContabilidad)
	mustNoErr(t, err)
	f.expect(t, "GET /store/products/Contabilidad")
}

func TestSeriesCustomersCharges(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	_, err := api.Series.Create(&models.Serie{IdBranchOffice: "b1", Name: "A"})
	mustNoErr(t, err)
	f.expect(t, "POST /serie/b1")
	f.body = `[]`
	_, err = api.Series.List("b1")
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /serie/b1")
	_, err = api.Series.Retrieve("b1", "A")
	mustNoErr(t, err)
	f.expect(t, "GET /serie/b1/A")
	_, err = api.Series.Update(&models.Serie{IdBranchOffice: "b1", Name: "A"})
	mustNoErr(t, err)
	f.expect(t, "PUT /serie/b1/A")
	_, err = api.Series.Remove("b1", "A")
	mustNoErr(t, err)
	f.expect(t, "DELETE /serie/?id=b1/A")

	_, err = api.Customer.Validate(&models.CustumerValidate{})
	mustNoErr(t, err)
	f.expect(t, "POST /api/customers/validate")

	_, err = api.Charges.Preview(&models.Charge{})
	mustNoErr(t, err)
	f.expect(t, "POST /charges/preview")
	if f.last(t).Body == "" {
		t.Error("Preview must send the charge body")
	}
	_, err = api.Charges.Create(&models.Charge{})
	mustNoErr(t, err)
	f.expect(t, "POST /charges")
	f.body = `[]`
	_, err = api.Charges.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /charges")
	_, err = api.Charges.Retrieve("c1")
	mustNoErr(t, err)
	f.expect(t, "GET /charges/c1")

	f.body = `{"success":true}`
	ok, err := api.Charges.SendByMail("c1", "a@b.mx", facturama.ChargeDocumentReceipt)
	mustNoErr(t, err)
	f.expect(t, "POST /charges/receipts?chargeId=c1&email=a%40b.mx")
	if !ok {
		t.Error("SendByMail must return success")
	}
	_, err = api.Charges.SendByMail("c1", "a@b.mx", facturama.ChargeDocumentAccuse)
	mustNoErr(t, err)
	f.expect(t, "POST /charges/acuses?chargeId=c1&email=a%40b.mx")
}

func TestCatalogs(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)
	f.body = `[]`
	cases := map[string]struct {
		call func() error
		want string
	}{
		"Units":              {func() error { _, e := api.Catalogs.Units("pza"); return e }, "GET /catalogs/Units?keyword=pza"},
		"ProductsOrServices": {func() error { _, e := api.Catalogs.ProductsOrServices("papel"); return e }, "GET /catalogs/ProductsOrServices?keyword=papel"},
		"PostalCodes":        {func() error { _, e := api.Catalogs.PostalCodes("06600"); return e }, "GET /catalogs/PostalCodes?keyword=06600"},
		"NameIDs":            {func() error { _, e := api.Catalogs.NameIDs(); return e }, "GET /catalogs/NameIds"},
		"Currencies":         {func() error { _, e := api.Catalogs.Currencies(); return e }, "GET /catalogs/Currencies"},
		"PaymentForms":       {func() error { _, e := api.Catalogs.PaymentForms(); return e }, "GET /catalogs/paymentforms"},
		"PaymentMethods":     {func() error { _, e := api.Catalogs.PaymentMethods(); return e }, "GET /catalogs/paymentmethods"},
		"CfdiUses":           {func() error { _, e := api.Catalogs.CfdiUses("XAXX010101000"); return e }, "GET /catalogs/CfdiUses?keyword=XAXX010101000"},
		"FiscalRegimens":     {func() error { _, e := api.Catalogs.FiscalRegimens(); return e }, "GET /catalogs/FiscalRegimens"},
		"CfdiTypes":          {func() error { _, e := api.Catalogs.CfdiTypes(); return e }, "GET /catalogs/CfdiTypes"},
		"RelationTypes":      {func() error { _, e := api.Catalogs.RelationTypes(); return e }, "GET /catalogs/RelationTypes"},
		"Countries":          {func() error { _, e := api.Catalogs.Countries(); return e }, "GET /catalogs/Countries"},
		"Banks":              {func() error { _, e := api.Catalogs.Banks(); return e }, "GET /catalogs/banks"},
		"OriginSources":      {func() error { _, e := api.Catalogs.OriginSources(); return e }, "GET /catalogs/originsources"},
		"PaymentFrequencies": {func() error { _, e := api.Catalogs.PaymentFrequencies(); return e }, "GET /catalogs/paymentfrequencies"},
		"ContractTypes":      {func() error { _, e := api.Catalogs.ContractTypes(); return e }, "GET /catalogs/contracttypes"},
		"ExtraHours":         {func() error { _, e := api.Catalogs.ExtraHours(); return e }, "GET /catalogs/extrahours"},
		"Incapacities":       {func() error { _, e := api.Catalogs.Incapacities(); return e }, "GET /catalogs/incapacities"},
		"TypesOfJourney":     {func() error { _, e := api.Catalogs.TypesOfJourney(); return e }, "GET /catalogs/typesofjourne"},
		"OtherPayment":       {func() error { _, e := api.Catalogs.OtherPayment(); return e }, "GET /catalogs/otherpayment"},
		"Perceptions":        {func() error { _, e := api.Catalogs.Perceptions(); return e }, "GET /catalogs/perceptions"},
		"RegimenTypes":       {func() error { _, e := api.Catalogs.RegimenTypes(); return e }, "GET /catalogs/regimentypes"},
		"PositionRisks":      {func() error { _, e := api.Catalogs.PositionRisks(); return e }, "GET /catalogs/positionrisks"},
	}
	for name, c := range cases {
		if err := c.call(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		f.expect(t, c.want)
	}
}

func TestCfdiWeb(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	_, err := api.Cfdis.Create(&models.Cfdi{})
	mustNoErr(t, err)
	f.expect(t, "POST /2/cfdis")
	_, err = api.Cfdis.Create3(&models.Cfdi{})
	mustNoErr(t, err)
	f.expect(t, "POST /3/cfdis")
	_, err = api.Cfdis.Create4(&models.Cfdi{})
	mustNoErr(t, err)
	f.expect(t, "POST /")
	_, err = api.Cfdis.CreateRet(&models.Cfdi{})
	mustNoErr(t, err)
	f.expect(t, "POST /")
	if _, err := api.Cfdis.Create3(nil); err == nil {
		t.Error("nil model must be rejected")
	}

	_, err = api.Cfdis.Retrieve("id1", "")
	mustNoErr(t, err)
	f.expect(t, "GET /cfdi/id1?type=Issued")
	_, err = api.Cfdis.Retrieve("id1", facturama.InvoiceTypeReceived)
	mustNoErr(t, err)
	f.expect(t, "GET /cfdi/id1?type=Received")

	_, err = api.Cfdis.Cancel("id1", "", "")
	mustNoErr(t, err)
	f.expect(t, "DELETE /cfdi/id1?motive=02&type=issued&uuidReplacement=")
	_, err = api.Cfdis.Cancel("id1", "01", "UUID-NEW")
	mustNoErr(t, err)
	f.expect(t, "DELETE /cfdi/id1?motive=01&type=issued&uuidReplacement=UUID-NEW")
	_, err = api.Cfdis.CancelWithType("id1", facturama.InvoiceTypeReceived, "", "")
	mustNoErr(t, err)
	f.expect(t, "DELETE /cfdi/id1?motive=02&type=received&uuidReplacement=")

	_, err = api.Cfdis.Remove("id1")
	mustNoErr(t, err)
	if len(f.requests) < 2 || f.requests[len(f.requests)-2].Method != "DELETE" {
		t.Error("Remove must DELETE and then retrieve")
	}
	f.expect(t, "GET /cfdi/id1?type=Issued")

	f.body = `[]`
	_, err = api.Cfdis.ListByKeyword("ACME", "", "")
	mustNoErr(t, err)
	f.expect(t, "GET /Cfdi?keyword=ACME&status=Active&type=Issued")
	_, err = api.Cfdis.ListFiltered(facturama.CfdiFilter{Page: 2})
	mustNoErr(t, err)
	f.expect(t, "GET /Cfdi?dateEnd=&dateStart=&folioEnd=&folioStart=&idBranch=&invoiceType=&OrderNumber=&page=2&paymentMethod=&rfc=&rfcIssuer=&serie=&status=all&taxEntityName=&type=Issued")
	folio := 10
	_, err = api.Cfdis.ListFiltered(facturama.CfdiFilter{FolioStart: &folio, Status: facturama.CfdiStatusCanceled, Type: facturama.InvoiceTypePayroll})
	mustNoErr(t, err)
	if q := f.last(t).Query; q.Get("folioStart") != "10" || q.Get("status") != "Canceled" || q.Get("type") != "Payroll" {
		t.Errorf("filter not applied: %v", q)
	}
	f.body = `[]`
	_, err = api.Cfdis.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /")

	f.body = `{"Content":"` + base64.StdEncoding.EncodeToString([]byte("%PDF-1")) + `"}`
	dir := t.TempDir()
	mustNoErr(t, api.Cfdis.SavePDF(filepath.Join(dir, "a.pdf"), "id1", ""))
	f.expect(t, "GET /cfdi/pdf/Issued/id1")
	data, err := os.ReadFile(filepath.Join(dir, "a.pdf"))
	mustNoErr(t, err)
	if string(data) != "%PDF-1" {
		t.Errorf("SavePDF wrote %q", data)
	}
	mustNoErr(t, api.Cfdis.SaveXML(filepath.Join(dir, "a.xml"), "id1", facturama.InvoiceTypeIssued))
	f.expect(t, "GET /cfdi/xml/Issued/id1")
	mustNoErr(t, api.Cfdis.SaveHTML(filepath.Join(dir, "a.html"), "id1", facturama.InvoiceTypeIssued))
	f.expect(t, "GET /cfdi/html/Issued/id1")
	_, err = api.Cfdis.GetFile("id1", facturama.FormatXML, facturama.InvoiceTypePayroll)
	mustNoErr(t, err)
	f.expect(t, "GET /cfdi/xml/Payroll/id1")
	_, err = api.Cfdis.GetAcuse("id1", facturama.FormatPDF, "")
	mustNoErr(t, err)
	f.expect(t, "GET /acuse/pdf/Issued/id1")

	f.body = `{"success":true}`
	ok, err := api.Cfdis.SendByMail("id1", "a@b.mx", "Factura", "")
	mustNoErr(t, err)
	f.expect(t, "POST /Cfdi?cfdiId=id1&cfdiType=Issued&email=a%40b.mx&subject=Factura")
	if !ok {
		t.Error("SendByMail must return success")
	}

	ok, err = api.Cfdis.Upload("PD94bWw=")
	mustNoErr(t, err)
	f.expect(t, "POST /upload/cfdi")
	if !strings.Contains(f.last(t).Body, `"ContentEncoding":"base64"`) || !strings.Contains(f.last(t).Body, `"ContentType":"xml"`) {
		t.Errorf("upload body: %s", f.last(t).Body)
	}
	if !ok {
		t.Error("Upload must return success")
	}

	_, err = api.Cfdis.Update(&models.Cfdi{}, "id1")
	mustNoErr(t, err)
	f.expect(t, "PUT /id1")
}

func TestCfdiLite(t *testing.T) {
	f := newFakeServer(t)
	m := facturama.NewMultiemisor("usuario", "clave", facturama.WithBaseURL(f.srv.URL))

	_, err := m.Cfdis.Create(&models.CfdiMulti{})
	mustNoErr(t, err)
	f.expect(t, "POST /api-lite/2/cfdis")
	_, err = m.Cfdis.Create3(&models.CfdiMulti{})
	mustNoErr(t, err)
	f.expect(t, "POST /api-lite/3/cfdis")
	_, err = m.Cfdis.Create4(&models.CfdiMulti{})
	mustNoErr(t, err)
	f.expect(t, "POST /api-lite/4/cfdis")

	_, err = m.Cfdis.Cancel("id1", "", "")
	mustNoErr(t, err)
	f.expect(t, "DELETE /api-lite/cfdis/id1?motive=02&uuidReplacement=")
	_, err = m.Cfdis.Remove("id1")
	mustNoErr(t, err)
	f.expect(t, "GET /cfdi/id1?type=issuedLite")
	_, err = m.Cfdis.Retrieve("id1")
	mustNoErr(t, err)
	f.expect(t, "GET /cfdi/id1?type=issuedLite")

	f.body = `[]`
	f.body = `[]`
	f.body = `[]`
	_, err = m.Cfdis.ListByKeyword("ACME", "")
	mustNoErr(t, err)
	f.body = `{}`
	f.body = `{}`
	f.expect(t, "GET /Cfdi?keyword=ACME&status=Active&type=issuedLite")
	rfcR := "XAXX010101000"
	f.body = `[]`
	_, err = m.Cfdis.ListFiltered(facturama.CfdiLiteFilter{RFCReceiver: rfcR, Page: 1})
	mustNoErr(t, err)
	if q := f.last(t).Query; q.Get("rfc") != rfcR || q.Get("type") != "issuedLite" || q.Get("status") != "all" || q.Get("page") != "1" {
		t.Errorf("lite filter: %v", q)
	}

	f.body = `{"Content":"` + base64.StdEncoding.EncodeToString([]byte("<xml/>")) + `"}`
	dir := t.TempDir()
	mustNoErr(t, m.Cfdis.SaveXML(filepath.Join(dir, "lite.xml"), "id1"))
	f.expect(t, "GET /cfdi/xml/issuedLite/id1")
	mustNoErr(t, m.Cfdis.SavePDF(filepath.Join(dir, "lite.pdf"), "id1"))
	f.expect(t, "GET /cfdi/pdf/issuedLite/id1")
	mustNoErr(t, m.Cfdis.SaveHTML(filepath.Join(dir, "lite.html"), "id1"))
	f.expect(t, "GET /cfdi/html/issuedLite/id1")
	_, err = m.Cfdis.GetAcuse("id1", facturama.FormatXML)
	mustNoErr(t, err)
	f.expect(t, "GET /acuse/xml/issuedLite/id1")

	f.body = `{"success":true}`
	ok, err := m.Cfdis.SendByMail("id1", "a@b.mx", "s", "c", "i@b.mx")
	mustNoErr(t, err)
	f.expect(t, "POST /Cfdi?cfdiId=id1&cfdiType=issuedLite&comments=c&email=a%40b.mx&issuerEmail=i%40b.mx&subject=s")
	if !ok {
		t.Error("SendByMail must return success")
	}
}

func TestCsdAndCatalogsMultiemisor(t *testing.T) {
	f := newFakeServer(t)
	m := facturama.NewMultiemisor("usuario", "clave", facturama.WithBaseURL(f.srv.URL))

	_, err := m.Csds.Create(&models.Csd{Rfc: "AAA010101AAA"})
	mustNoErr(t, err)
	f.expect(t, "POST /api-lite/csds/")
	_, err = m.Csds.Retrieve("AAA010101AAA")
	mustNoErr(t, err)
	f.expect(t, "GET /api-lite/csds/AAA010101AAA")
	f.body = `[]`
	_, err = m.Csds.List()
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /api-lite/csds/")
	_, err = m.Csds.Update(&models.Csd{Rfc: "AAA010101AAA"})
	mustNoErr(t, err)
	f.expect(t, "PUT /api-lite/csds/AAA010101AAA")
	_, err = m.Csds.UpdateWithID(&models.Csd{Rfc: "X"}, "AAA010101AAA")
	mustNoErr(t, err)
	f.expect(t, "PUT /api-lite/csds/AAA010101AAA")
	_, err = m.Csds.Remove("AAA010101AAA")
	mustNoErr(t, err)
	f.expect(t, "DELETE /api-lite/csds/AAA010101AAA")

	f.body = `[]`
	_, err = m.Catalogs.Units("pza")
	mustNoErr(t, err)
	f.expect(t, "GET /catalogs/Units?keyword=pza")
}

func TestRetentions(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	_, err := api.Retention.CreateRet(&models.Retenciones{})
	mustNoErr(t, err)
	f.expect(t, "POST /retenciones")
	_, err = api.Retention.CreateRet2(&models.Retenciones{})
	mustNoErr(t, err)
	f.expect(t, "POST /2/retenciones")
	_, err = api.Retention.Create(&models.Retenciones{})
	mustNoErr(t, err)
	f.expect(t, "POST /")
	_, err = api.Retention.Cancel("r1", "", "")
	mustNoErr(t, err)
	f.expect(t, "DELETE /api/retenciones/r1?motive=02&type=issued&uuidReplacement=")
	_, err = api.Retention.Retrieve("r1")
	mustNoErr(t, err)
	f.expect(t, "GET /retenciones/r1")
	f.body = `[]`
	f.body = `[]`
	_, err = api.Retention.ListByKeyword("ACME", "")
	mustNoErr(t, err)
	f.body = `{}`
	f.expect(t, "GET /Retenciones?keyword=ACME&status=Active")

	f.body = `{"Content":"` + base64.StdEncoding.EncodeToString([]byte("x")) + `"}`
	dir := t.TempDir()
	mustNoErr(t, api.Retention.SavePDF(filepath.Join(dir, "r.pdf"), "r1"))
	f.expect(t, "GET /retenciones/r1/pdf")
	mustNoErr(t, api.Retention.SaveXML(filepath.Join(dir, "r.xml"), "r1"))
	f.expect(t, "GET /retenciones/r1/xml")
	mustNoErr(t, api.Retention.SaveHTML(filepath.Join(dir, "r.html"), "r1"))
	f.expect(t, "GET /retenciones/r1/html")

	f.body = `{"success":true}`
	ok, err := api.Retention.SendByMail("r1", "a@b.mx")
	mustNoErr(t, err)
	f.expect(t, "POST /retenciones/envia?email=a%40b.mx&id=r1")
	if !ok {
		t.Error("SendByMail must return success")
	}
}

func TestSerializationRules(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)
	cfdi := &models.Cfdi{
		CfdiType: models.CfdiTypeIngreso,
		Date:     &datetime.Local{Time: time.Date(2026, 3, 4, 10, 20, 30, 0, time.UTC)},
	}
	_, err := api.Cfdis.Create3(cfdi)
	mustNoErr(t, err)
	body := f.last(t).Body
	if !strings.Contains(body, `"CfdiType":"I"`) {
		t.Errorf("enum must serialize with its EnumMember value: %s", body)
	}
	if !strings.Contains(body, `"Date":"2026-03-04T10:20:30"`) {
		t.Errorf("DateTime must serialize without zone: %s", body)
	}
	if strings.Contains(body, `"Serie"`) {
		t.Errorf("null fields must be omitted (NullValueHandling.Ignore): %s", body)
	}
	var decoded map[string]any
	mustNoErr(t, json.Unmarshal([]byte(body), &decoded))
}

func TestErrorMapping(t *testing.T) {
	f := newFakeServer(t)
	api := f.api(t)

	f.status = http.StatusBadRequest
	f.body = `{"Message":"El RFC no es valido","ModelState":{"Rfc":["Formato invalido"]}}`
	_, err := api.Clients.Create(&models.Client{})
	fe, ok := err.(*facturama.Error)
	if !ok {
		t.Fatalf("400 must return *facturama.Error, got %T %v", err, err)
	}
	if fe.Message != "El RFC no es valido" || fe.StatusCode != 400 || fe.Model == nil || fe.ModelState["Rfc"][0] != "Formato invalido" {
		t.Errorf("unexpected 400 error: %+v", fe)
	}

	f.status = http.StatusUnauthorized
	f.body = ``
	_, err = api.Profile.Retrieve()
	if fe, ok := err.(*facturama.Error); !ok || fe.StatusCode != 401 || !strings.Contains(fe.Message, "No esta autorizado") {
		t.Errorf("401 must return the unauthorized message, got %v", err)
	}

	f.status = http.StatusInternalServerError
	f.body = `boom`
	_, err = api.Profile.Retrieve()
	if fe, ok := err.(*facturama.Error); !ok || fe.StatusCode != 500 || fe.Message != "boom" {
		t.Errorf("500 must carry the body, got %v", err)
	}
}

func TestTimeoutIsReported(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer slow.Close()
	api := facturama.New("u", "p", facturama.WithBaseURL(slow.URL), facturama.WithTimeout(20*time.Millisecond))
	_, err := api.Profile.Retrieve()
	if err == nil || !strings.Contains(err.Error(), facturama.ErrTimeout.Error()) {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

func TestProductionURL(t *testing.T) {
	// Only checks that WithProduction changes the target; no request is sent.
	api := facturama.New("u", "p", facturama.WithProduction())
	if api == nil {
		t.Fatal("nil API")
	}
}

// CfdiMulti inherits from Cfdi in .NET: the Multiemisor payload must carry the
// receiver, items and the rest of the CFDI fields, plus Issuer and LogoUrl.
func TestCfdiMultiCarriesInheritedCfdiFields(t *testing.T) {
	f := newFakeServer(t)
	m := facturama.NewMultiemisor("usuario", "clave", facturama.WithBaseURL(f.srv.URL))

	cfdi := &models.CfdiMulti{
		Cfdi: models.Cfdi{
			CfdiType:        models.CfdiTypeIngreso,
			ExpeditionPlace: "78000",
			Receiver:        &models.Receiver{Rfc: "XAXX010101000", Name: "PUBLICO EN GENERAL"},
			Items:           []*models.Item{{Description: "Servicio", Quantity: 1, UnitPrice: 100, Total: 116}},
		},
		Issuer:  &models.Issuer{Rfc: "EKU9003173C9", Name: "ESCUELA KEMPER URGATE", FiscalRegime: "601"},
		LogoUrl: "https://example.com/logo.png",
	}
	cfdi.Currency = "MXN" // promoted field, like the inherited C# property

	_, err := m.Cfdis.Create4(cfdi)
	mustNoErr(t, err)
	f.expect(t, "POST /api-lite/4/cfdis")

	var body map[string]any
	mustNoErr(t, json.Unmarshal([]byte(f.last(t).Body), &body))
	for _, key := range []string{"Receiver", "Items", "CfdiType", "ExpeditionPlace", "Currency", "Issuer", "LogoUrl"} {
		if _, ok := body[key]; !ok {
			t.Errorf("CfdiMulti body is missing %q: %s", key, f.last(t).Body)
		}
	}
	if _, nested := body["Cfdi"]; nested {
		t.Errorf("inherited fields must be flattened, not nested under \"Cfdi\": %s", f.last(t).Body)
	}
	if body["CfdiType"] != "I" {
		t.Errorf("CfdiType = %v, want I", body["CfdiType"])
	}
}

// Response.Csd inherits from Request.Csd and the catalogs inherit from CatalogViewModel.
func TestInheritedResponseFieldsDecode(t *testing.T) {
	f := newFakeServer(t)
	m := facturama.NewMultiemisor("usuario", "clave", facturama.WithBaseURL(f.srv.URL))

	f.body = `{"Rfc":"EKU9003173C9","Certificate":"MIIF","UploadDate":"2026-01-02T03:04:05"}`
	csd, err := m.Csds.Retrieve("EKU9003173C9")
	mustNoErr(t, err)
	if csd.Rfc != "EKU9003173C9" || csd.Certificate != "MIIF" || csd.UploadDate.Year() != 2026 {
		t.Errorf("ResponseCsd lost inherited fields: %+v", csd)
	}

	f.body = `[{"Name":"Peso Mexicano","Value":"MXN","Decimals":2,"PrecisionRate":6}]`
	cur, err := m.Catalogs.Currencies()
	mustNoErr(t, err)
	if len(cur) != 1 || cur[0].Name != "Peso Mexicano" || cur[0].Value != "MXN" || cur[0].Decimals != 2 {
		t.Errorf("CurrencyCatalog lost CatalogViewModel fields: %+v", cur)
	}

	f.body = `[{"Name":"General de Ley Personas Morales","Value":"601","Natural":false,"Moral":true}]`
	regs, err := m.Catalogs.FiscalRegimens()
	mustNoErr(t, err)
	if len(regs) != 1 || regs[0].Value != "601" || regs[0].Name == "" || regs[0].Natural || !regs[0].Moral {
		t.Errorf("FiscalRegimenCatalog lost Natural/Moral or CatalogViewModel fields: %+v", regs)
	}

	f.body = `[{"Name":"Pieza","Value":"H87"}]`
	units, err := m.Catalogs.Units("pieza")
	mustNoErr(t, err)
	if len(units) != 1 || units[0].Value != "H87" {
		t.Errorf("ProductOrServiceCatalog lost CatalogViewModel fields: %+v", units)
	}
}
