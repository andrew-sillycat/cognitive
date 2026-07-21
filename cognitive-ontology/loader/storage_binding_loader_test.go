package loader

import (
	"strings"
	"testing"
)

func TestParseStorageBindingCatalog(t *testing.T) {
	catalog, err := ParseStorageBindingCatalog([]byte(`
version: "2026-07-21"
environment: production
storage_bindings:
  - ref: sensor-temperature
    entity_type: Sensor
    feature: temperature
    connector_ref: connector.telemetry
    locator:
      measurement: sensor_temperature
    capabilities: [filter, range]
`))
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Version != "2026-07-21" || len(catalog.Bindings) != 1 || catalog.Bindings[0].ConnectorRef != "connector.telemetry" {
		t.Fatalf("catalog = %#v", catalog)
	}
}

func TestParseStorageBindingCatalogRejectsRuntimeConnectionDetails(t *testing.T) {
	for name, yaml := range map[string]string{
		"endpoint connector": `
version: "1"
storage_bindings:
  - ref: series
    entity_type: Sensor
    feature: temperature
    connector_ref: https://tsdb.internal
`,
		"secret locator": `
version: "1"
storage_bindings:
  - ref: series
    entity_type: Sensor
    feature: temperature
    connector_ref: connector.telemetry
    locator:
      api_key: forbidden
`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseStorageBindingCatalog([]byte(yaml))
			if err == nil || (!strings.Contains(err.Error(), "endpoint") && !strings.Contains(err.Error(), "credential")) {
				t.Fatalf("expected deployment-neutral validation error, got %v", err)
			}
		})
	}
}
