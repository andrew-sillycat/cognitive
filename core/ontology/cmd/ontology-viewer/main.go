package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	pgstore "github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

//go:embed templates/*.html
var templateFS embed.FS

var (
	tmpl      *template.Template
	kernel    *runtime.Kernel
	store     registry.RegistryStore
	provStore *pgstore.ProvenanceStore
	db        *sql.DB
)

func main() {
	var err error
	db, err = pgstore.Open(context.Background(), os.Getenv("SUPABASE_DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	model, err := loader.LoadYAML(os.Getenv("HARVEST_MODEL_PACK"))
	if err != nil {
		log.Fatal(err)
	}
	kernel = runtime.NewKernel(model)
	store = pgstore.NewRegistryStore(db)
	provStore = pgstore.NewProvenanceStore(db)

	funcMap := template.FuncMap{
		"join": strings.Join,
		"mul":  func(a float64, b float64) float64 { return a * b },
	}
	tmpl = template.Must(template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html"))

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/types/", handleType)
	http.HandleFunc("/entities", handleEntities)
	http.HandleFunc("/entity/", handleEntity)
	http.HandleFunc("/graph", handleGraph)
	http.HandleFunc("/schema-graph", handleSchemaGraph)
	http.HandleFunc("/provenance/", handleProvenance)

	fmt.Println("ontology-viewer running at http://localhost:8080 (Supabase)")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
