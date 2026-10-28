package fact

import "fmt"

type AdapterID string

const (
	AdapterSQLite AdapterID = "sqlite"
	AdapterMySQL  AdapterID = "mysql"
)

type Capabilities struct {
	AppendOnly       bool
	TemporalQuery    bool
	Transactions     bool
	BatchWrite       bool
	SnapshotManifest bool
	LargeObject      bool
}

type AdapterDescriptor struct {
	ID              AdapterID
	Version         string
	ContractVersion string
	Capabilities    Capabilities
}

func (d AdapterDescriptor) Validate() error {
	if d.ID == "" {
		return fmt.Errorf("adapter id is required")
	}
	if d.Version == "" {
		return fmt.Errorf("adapter version is required")
	}
	if d.ContractVersion == "" {
		return fmt.Errorf("adapter contract version is required")
	}
	if !d.Capabilities.AppendOnly || !d.Capabilities.TemporalQuery || !d.Capabilities.SnapshotManifest {
		return fmt.Errorf("adapter %q lacks required fact-store capabilities", d.ID)
	}
	return nil
}

func BuiltinAdapters() []AdapterDescriptor {
	capabilities := Capabilities{AppendOnly: true, TemporalQuery: true, Transactions: true, BatchWrite: true, SnapshotManifest: true}
	return []AdapterDescriptor{
		{ID: AdapterSQLite, Version: "v1", ContractVersion: "fact-storage/v1", Capabilities: capabilities},
		{ID: AdapterMySQL, Version: "v1", ContractVersion: "fact-storage/v1", Capabilities: capabilities},
	}
}

func BuiltinAdapter(id AdapterID) (AdapterDescriptor, error) {
	for _, adapter := range BuiltinAdapters() {
		if adapter.ID == id {
			return adapter, nil
		}
	}
	return AdapterDescriptor{}, fmt.Errorf("unknown built-in adapter %q", id)
}
