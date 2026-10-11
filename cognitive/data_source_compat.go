package cognitive

import (
	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
)

// Data source discovery and schema caching are Foundry data-supply concerns.
// Keep these aliases for the existing HTTP and command assembly contracts.
type DataSourceService = foundrydatasupply.DataSourceService
type DataSourceSchemaCache = foundrydatasupply.DataSourceSchemaCache
type DataSourceSummary = foundrydatasupply.DataSourceSummary
type DataSourceListResponse = foundrydatasupply.DataSourceListResponse
type DataSourceField = foundrydatasupply.DataSourceField
type DataSourceSchema = foundrydatasupply.DataSourceSchema
type MemSchemaCache = foundrydatasupply.MemSchemaCache
type SQLiteSchemaCache = foundrydatasupply.SQLiteSchemaCache
type MySQLSchemaCache = foundrydatasupply.MySQLSchemaCache

func NewDataSourceService(snap SnapshotProvider, store MappingStore, cache DataSourceSchemaCache) *DataSourceService {
	return foundrydatasupply.NewDataSourceService(snapshot.Provider(snap), store, cache)
}

var NewMemSchemaCache = foundrydatasupply.NewMemSchemaCache
var NewSQLiteSchemaCache = foundrydatasupply.NewSQLiteSchemaCache
var NewMySQLSchemaCache = foundrydatasupply.NewMySQLSchemaCache
