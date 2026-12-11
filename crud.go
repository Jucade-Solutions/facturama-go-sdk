package facturama

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// crudService implements the generic operations of the .NET CrudService<TI, TO>:
// TI is the request model and TO the response model.
type crudService[TI any, TO any] struct {
	c   *httpClient
	uri string
}

// Retrieve returns the resource with the given id.
func (s *crudService[TI, TO]) Retrieve(id string) (*TO, error) {
	return call[*TO](s.c, http.MethodGet, s.uri+url.PathEscape(id), nil, nil)
}

// List returns all the resources of the collection.
func (s *crudService[TI, TO]) List() ([]*TO, error) {
	return call[[]*TO](s.c, http.MethodGet, s.uri, nil, nil)
}

// Create creates a resource (POST to the collection).
func (s *crudService[TI, TO]) Create(obj *TI) (*TO, error) {
	return s.post(obj, "")
}

// Create3 creates a resource using the CFDI 4.0 flow (same endpoint as Create).
func (s *crudService[TI, TO]) Create3(obj *TI) (*TO, error) {
	return s.post(obj, "")
}

// Create4 creates a resource (same endpoint as Create).
func (s *crudService[TI, TO]) Create4(obj *TI) (*TO, error) {
	return s.post(obj, "")
}

// CreateRet creates a resource (same endpoint as Create).
func (s *crudService[TI, TO]) CreateRet(obj *TI) (*TO, error) {
	return s.post(obj, "")
}

// CreateRet2 creates a resource (same endpoint as Create).
func (s *crudService[TI, TO]) CreateRet2(obj *TI) (*TO, error) {
	return s.post(obj, "")
}

// Remove deletes the resource with the given id. The id is sent as the "id"
// query parameter, as the .NET SDK does.
func (s *crudService[TI, TO]) Remove(id string) (*TO, error) {
	if id == "" {
		return nil, errEmptyArg("id")
	}
	return call[*TO](s.c, http.MethodDelete, s.uri, url.Values{"id": {id}}, nil)
}

// Update replaces the resource with the given id.
func (s *crudService[TI, TO]) Update(model *TI, id string) (*TO, error) {
	if model == nil {
		return nil, errNilArg("model")
	}
	return call[*TO](s.c, http.MethodPut, s.uri+url.PathEscape(id), nil, model)
}

func (s *crudService[TI, TO]) post(obj *TI, suffix string) (*TO, error) {
	if obj == nil {
		return nil, errNilArg("obj")
	}
	return call[*TO](s.c, http.MethodPost, s.uri+suffix, nil, obj)
}

func errNilArg(name string) error {
	return fmt.Errorf("facturama: argument %q must not be nil", name)
}

func errEmptyArg(name string) error {
	return errors.New("facturama: argument " + name + " must not be empty")
}
