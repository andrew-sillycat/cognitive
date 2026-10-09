package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dintal.io/harvest/cognitive"
	"dintal.io/ontology/schema"
)

func TestBusinessResourceRoutes(t *testing.T) {
	runtime := cognitive.NewRuntimeBusinessResourceRegistry()
	runtime.Upsert(cognitive.RuntimeBusinessResource{
		ID: "catalog-api", Name: "Catalog API", Type: "api", ResourceRef: "api://catalog@1", Status: cognitive.BusinessResourceReady,
	})
	service := cognitive.NewBusinessResourceService(nil, cognitive.StaticSnapshot{Model: &schema.OntologyModel{}}, runtime)
	handler := NewHandler(Deps{BusinessResource: service})

	request := httptest.NewRequest(http.MethodGet, "/api/cognitive/resources?type=api", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var catalog cognitive.BusinessResourceCatalogResponse
	if err := json.Unmarshal(response.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.Total != 1 || catalog.Items[0].ResourceRef != "api://catalog@1" {
		t.Fatalf("catalog = %#v", catalog)
	}

	summaryRequest := httptest.NewRequest(http.MethodGet, "/api/cognitive/resources/summary", nil)
	summaryResponse := httptest.NewRecorder()
	handler.ServeHTTP(summaryResponse, summaryRequest)
	if summaryResponse.Code != http.StatusOK {
		t.Fatalf("summary status = %d, body = %s", summaryResponse.Code, summaryResponse.Body.String())
	}
}
