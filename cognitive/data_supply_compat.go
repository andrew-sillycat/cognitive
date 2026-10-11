package cognitive

import (
	"fmt"
	"time"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
)

// Data supply now belongs to Foundry. These aliases preserve the existing
// Cognitive HTTP and composition APIs while the data-center handlers migrate
// to foundry/datasupply directly.
type DataSupplyStore = foundrydatasupply.DataSupplyStore
type DataSourceRecord = foundrydatasupply.DataSourceRecord
type DataSourceObject = foundrydatasupply.DataSourceObject
type DataSourceObjField = foundrydatasupply.DataSourceObjField
type ConsumerGroupInfo = foundrydatasupply.ConsumerGroupInfo
type FileDirectoryInfo = foundrydatasupply.FileDirectoryInfo
type DataSourcePermission = foundrydatasupply.DataSourcePermission
type DataSupplySummaryResponse = foundrydatasupply.DataSupplySummaryResponse
type DataSupplyListResponse = foundrydatasupply.DataSupplyListResponse
type DataSupplyListItem = foundrydatasupply.DataSupplyListItem
type DataSupplyDetailResponse = foundrydatasupply.DataSupplyDetailResponse
type DataSupplyPermissionsResponse = foundrydatasupply.DataSupplyPermissionsResponse
type DataSupplyRegisterRequest = foundrydatasupply.DataSupplyRegisterRequest
type DataSupplyRegisterResponse = foundrydatasupply.DataSupplyRegisterResponse
type DataSupplyTestConnectionResponse = foundrydatasupply.DataSupplyTestConnectionResponse
type DataSupplyRefreshSchemaResponse = foundrydatasupply.DataSupplyRefreshSchemaResponse
type DataSupplyService = foundrydatasupply.DataSupplyService
type DataSupplyUpdateRequest = foundrydatasupply.DataSupplyUpdateRequest
type DataSupplyUpdateResponse = foundrydatasupply.DataSupplyUpdateResponse
type DataSupplyDeleteResponse = foundrydatasupply.DataSupplyDeleteResponse
type DataSupplyDeleteConflict = foundrydatasupply.DataSupplyDeleteConflict
type FieldMappingRequest = foundrydatasupply.FieldMappingRequest
type FieldMappingItem = foundrydatasupply.FieldMappingItem
type FieldMappingResponse = foundrydatasupply.FieldMappingResponse
type FieldMappingInvalid = foundrydatasupply.FieldMappingInvalid
type FieldUnmappingRequest = foundrydatasupply.FieldUnmappingRequest
type MappingTargetItem = foundrydatasupply.MappingTargetItem
type MappingTargetsResponse = foundrydatasupply.MappingTargetsResponse
type DuplicateNameError = foundrydatasupply.DuplicateNameError
type AnalyzeFileResult = foundrydatasupply.AnalyzeFileResult
type AnalyzedField = foundrydatasupply.AnalyzedField
type ImportConfirmRequest = foundrydatasupply.ImportConfirmRequest
type ImportConfirmField = foundrydatasupply.ImportConfirmField
type ImportConfirmResponse = foundrydatasupply.ImportConfirmResponse
type ImportFormatError = foundrydatasupply.ImportFormatError
type MySQLDataSupplyStore = foundrydatasupply.MySQLDataSupplyStore
type SQLiteDataSupplyStore = foundrydatasupply.SQLiteDataSupplyStore
type MemDataSupplyStore = foundrydatasupply.MemDataSupplyStore

var NewMySQLDataSupplyStore = foundrydatasupply.NewMySQLDataSupplyStore
var NewSQLiteDataSupplyStore = foundrydatasupply.NewSQLiteDataSupplyStore
var NewMemDataSupplyStore = foundrydatasupply.NewMemDataSupplyStore
var NewEmptyMemDataSupplyStore = foundrydatasupply.NewEmptyMemDataSupplyStore

func NewDataSupplyService(store DataSupplyStore, snap SnapshotProvider, bindings MappingStore) *DataSupplyService {
	return foundrydatasupply.NewDataSupplyService(store, snapshot.Provider(snap), bindings)
}

// Small helpers remain as compatibility functions because several older
// Cognitive projections used them while the data-supply package was still
// embedded in the monolith.
func countFields(rec *DataSourceRecord) (total, mapped int) {
	if rec == nil {
		return 0, 0
	}
	for _, object := range rec.Objects {
		total += len(object.Fields)
		for _, field := range object.Fields {
			if field.MappedTo != nil {
				mapped++
			}
		}
	}
	return total, mapped
}

func extractHost(conn map[string]any) string {
	if conn == nil {
		return ""
	}
	if host, ok := conn["host"]; ok {
		value := fmt.Sprintf("%v", host)
		if port, ok := conn["port"]; ok {
			value += fmt.Sprintf(":%v", port)
		}
		return value
	}
	for _, key := range []string{"base_url", "broker", "path"} {
		if value, ok := conn[key]; ok {
			return fmt.Sprintf("%v", value)
		}
	}
	return ""
}

func defaultStr2(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
