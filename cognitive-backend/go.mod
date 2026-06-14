module dintal.io/harvest

go 1.25.0

require (
	dintal.io/ontology v0.0.0
	github.com/go-sql-driver/mysql v1.10.0
)

require github.com/cloudflare/ahocorasick v0.0.0-20240916140611-054963ec9396 // indirect

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	gopkg.in/yaml.v3 v3.0.1
)

replace dintal.io/ontology => ../dintal-ontology
