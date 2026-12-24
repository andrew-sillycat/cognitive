package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dintal.io/harvest/foundry/catalog"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBusinessResourceRoutes(t *testing.T) {
	runtime := catalog.NewRuntimeBusinessResourceRegistry()
	runtime.Upsert(catalog.RuntimeBusinessResource{
		ID: "catalog-api", Name: "Catalog API", Type: "api", ResourceRef: "api://catalog@1", Status: catalog.BusinessResourceReady,
	})
	service := catalog.NewBusinessResourceService(nil, snapshot.Static{Model: &schema.OntologyModel{}}, runtime)
	handler := NewHandler(Deps{BusinessResource: service})

	request := httptest.NewRequest(http.MethodGet, "/api/cognitive/resources?type=api", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var catalogResp catalog.BusinessResourceCatalogResponse
	if err := json.Unmarshal(response.Body.Bytes(), &catalogResp); err != nil {
		t.Fatal(err)
	}
	if catalogResp.Total != 1 || catalogResp.Items[0].ResourceRef != "api://catalog@1" {
		t.Fatalf("catalog = %#v", catalogResp)
	}

	summaryRequest := httptest.NewRequest(http.MethodGet, "/api/cognitive/resources/summary", nil)
	summaryResponse := httptest.NewRecorder()
	handler.ServeHTTP(summaryResponse, summaryRequest)
	if summaryResponse.Code != http.StatusOK {
		t.Fatalf("summary status = %d, body = %s", summaryResponse.Code, summaryResponse.Body.String())
	}
}
