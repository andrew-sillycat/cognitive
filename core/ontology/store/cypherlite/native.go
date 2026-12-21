//go:build cgo && ((darwin && arm64) || (linux && (amd64 || arm64)))

// Package cypherlite provides the native projection runtime shared by both applications.
package cypherlite

/*
// Checkout builds use local artifacts. External builds get the include and
// library directories from scripts/cypherlite/with-native.sh.
#cgo !cypherlite_external CFLAGS: -I${SRCDIR}/native/include
#cgo !cypherlite_external,darwin,arm64 LDFLAGS: -L${SRCDIR}/native/darwin_arm64
#cgo !cypherlite_external,linux,amd64 LDFLAGS: -L${SRCDIR}/native/linux_amd64
#cgo !cypherlite_external,linux,arm64 LDFLAGS: -L${SRCDIR}/native/linux_arm64
#cgo darwin,arm64 LDFLAGS: -lcypherlite_ffi -framework CoreFoundation -framework Security -lpthread -ldl -lm
#cgo linux LDFLAGS: -lcypherlite_ffi -lpthread -ldl -lm
#define CYL_FEATURE_HYPERGRAPH 1
#include "cypherlite.h"
#include <stdlib.h>

static bool go_cyl_get_bool(CylValue v) { return v.payload.boolean; }
static int64_t go_cyl_get_int64(CylValue v) { return v.payload.int64; }
extern CylDb *cognitive_open_projection(const char*, CylError*);
extern const char *cognitive_string_cell(const CylResult*, uint64_t, uint32_t, size_t*);
static CylBytes go_cyl_get_bytes(CylValue v) { return v.payload.bytes; }
static uint64_t go_cyl_get_node_id(CylValue v) { return v.payload.node_id; }
static uint64_t go_cyl_get_edge_id(CylValue v) { return v.payload.edge_id; }
*/
import "C"

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

// Spec: SUB-00, SUB-04 | Enforces: ARCH-01 (zero float64 FFI bridge), ARCH-02 (no LLM SDK)

const (
	cylTagNull    = 0
	cylTagBool    = 1
	cylTagInt64   = 2
	cylTagFloat64 = 3
	cylTagString  = 4
	cylTagBytes   = 5
	cylTagList    = 6
	cylTagNode    = 7
	cylTagEdge    = 8
	cylTagDT      = 9
)

func CypherLiteAvailable() bool { _, version, _ := CypherLiteBackendInfo(); return version != "" }

func CypherLiteBackendInfo() (name, version, features string) {
	v := ""
	if cv := C.cyl_version(); cv != nil {
		v = C.GoString(cv)
	}
	f := ""
	if cf := C.cyl_features(); cf != nil {
		f = C.GoString(cf)
	}
	return "cypherlite", v, f
}

type CylDB struct {
	ptr *C.CylDb
	tx  *C.CylTx
	mu  sync.Mutex
}

func OpenCylDB(path string) (*CylDB, error) { return open(path, false) }

// OpenProjection is only for disposable read projections. The caller owns
// the private directory and must remove it after closing the database.
func OpenProjection(path string) (*CylDB, error) { return open(path, true) }

func open(path string, temporary bool) (*CylDB, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if path == "" || strings.ContainsRune(path, 0) {
		return nil, fmt.Errorf("cypherlite: invalid path")
	}
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var code C.CylError
	var ptr *C.CylDb
	if temporary {
		ptr = C.cognitive_open_projection(cPath, &code)
	} else {
		ptr = C.cyl_db_open(cPath, &code)
	}
	if ptr == nil {
		return nil, cylErrorFromCode(code)
	}
	return &CylDB{ptr: ptr}, nil
}

func (db *CylDB) Close() error {
	if db == nil {
		return nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.tx != nil {
		C.cyl_tx_rollback(db.tx)
		db.tx = nil
	}
	if db.ptr != nil {
		C.cyl_db_close(db.ptr)
		db.ptr = nil
	}
	return nil
}

func (db *CylDB) Exec(query string, params map[string]any) ([]map[string]any, []string, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.ptr == nil {
		return nil, nil, fmt.Errorf("cypherlite: database closed")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if strings.ContainsRune(query, 0) {
		return nil, nil, fmt.Errorf("cypherlite: invalid query")
	}
	for k, v := range params {
		val, _ := v.(string)
		if strings.ContainsRune(k, 0) || strings.ContainsRune(val, 0) {
			return nil, nil, fmt.Errorf("cypherlite: invalid string parameter")
		}
	}
	cQuery := C.CString(query)
	defer C.free(unsafe.Pointer(cQuery))

	var resPtr *C.CylResult
	var errCode C.CylError

	if len(params) == 0 {
		if db.tx != nil {
			resPtr = C.cyl_tx_execute(db.tx, cQuery, &errCode)
		} else {
			resPtr = C.cyl_db_execute(db.ptr, cQuery, &errCode)
		}
		if resPtr == nil {
			return nil, nil, cylErrorFromCode(errCode)
		}
	} else {
		n := len(params)
		keys := make([]*C.char, 0, n)
		vals := make([]C.CylValue, 0, n)
		allocStrs := make([]unsafe.Pointer, 0, n)
		cleanup := func() {
			for _, k := range keys {
				C.free(unsafe.Pointer(k))
			}
			for _, s := range allocStrs {
				C.free(s)
			}
		}
		defer cleanup()

		for k, v := range params {
			ck := C.CString(k)
			keys = append(keys, ck)
			switch tv := v.(type) {
			case nil:
				vals = append(vals, C.cyl_param_null())
			case bool:
				vals = append(vals, C.cyl_param_bool(C.bool(tv)))
			case int64:
				vals = append(vals, C.cyl_param_int64(C.int64_t(tv)))
			case int:
				vals = append(vals, C.cyl_param_int64(C.int64_t(tv)))
			case string:
				cs := C.CString(tv)
				allocStrs = append(allocStrs, unsafe.Pointer(cs))
				vals = append(vals, C.cyl_param_string(cs))
			case []byte:
				if len(tv) == 0 {
					vals = append(vals, C.cyl_param_bytes(nil, 0))
				} else {
					p := C.CBytes(tv)
					allocStrs = append(allocStrs, p)
					vals = append(vals, C.cyl_param_bytes((*C.uint8_t)(p), C.uint32_t(len(tv))))
				}
			default:
				return nil, nil, fmt.Errorf("ARCH_01_PARAM_FORBIDDEN: unsupported or floating-point Cypher parameter %q (%T)", k, v)
			}
		}

		if db.tx != nil {
			resPtr = C.cyl_tx_execute_with_params(db.tx, cQuery, (**C.char)(unsafe.Pointer(&keys[0])), (*C.CylValue)(unsafe.Pointer(&vals[0])), C.uint32_t(n), &errCode)
		} else {
			resPtr = C.cyl_db_execute_with_params(
				db.ptr,
				cQuery,
				(**C.char)(unsafe.Pointer(&keys[0])),
				(*C.CylValue)(unsafe.Pointer(&vals[0])),
				C.uint32_t(n),
				&errCode,
			)
		}
		if resPtr == nil {
			return nil, nil, cylErrorFromCode(errCode)
		}
	}
	defer C.cyl_result_free(resPtr)

	colCnt := int(C.cyl_result_column_count(resPtr))
	cols := make([]string, colCnt)
	for i := 0; i < colCnt; i++ {
		if cn := C.cyl_result_column_name(resPtr, C.uint32_t(i)); cn != nil {
			cols[i] = C.GoString(cn)
		}
	}

	rowCnt := int(C.cyl_result_row_count(resPtr))
	rows := make([]map[string]any, 0, rowCnt)
	for r := 0; r < rowCnt; r++ {
		rowMap := make(map[string]any, colCnt)
		for c := 0; c < colCnt; c++ {
			cv := C.cyl_result_get(resPtr, C.uint64_t(r), C.uint32_t(c))
			if cv.tag == cylTagString {
				var n C.size_t
				str := C.cognitive_string_cell(resPtr, C.uint64_t(r), C.uint32_t(c), &n)
				if str == nil || n > 1<<31-1 {
					return nil, nil, fmt.Errorf("cypherlite: invalid text cell")
				}
				rowMap[cols[c]] = C.GoStringN(str, C.int(n))
				continue
			}
			val, convErr := decodeCylValueZeroFloat(cv)
			if convErr != nil {
				return nil, nil, convErr
			}
			rowMap[cols[c]] = val
		}
		rows = append(rows, rowMap)
	}
	return rows, cols, nil
}

func decodeCylValueZeroFloat(cv C.CylValue) (any, error) {
	switch cv.tag {
	case cylTagNull:
		return nil, nil
	case cylTagBool:
		return bool(C.go_cyl_get_bool(cv)), nil
	case cylTagInt64, cylTagDT:
		return int64(C.go_cyl_get_int64(cv)), nil
	case cylTagFloat64:
		return nil, fmt.Errorf("ARCH_01_FLOAT_FORBIDDEN: CypherLite returned floating-point value; all monetary/ratio values must be int64")
	case cylTagBytes:
		cb := C.go_cyl_get_bytes(cv)
		if cb.data == nil || cb.len == 0 {
			return []byte{}, nil
		}
		return C.GoBytes(unsafe.Pointer(cb.data), C.int(cb.len)), nil
	case cylTagNode:
		return fmt.Sprintf("node:%d", uint64(C.go_cyl_get_node_id(cv))), nil
	case cylTagEdge:
		return fmt.Sprintf("edge:%d", uint64(C.go_cyl_get_edge_id(cv))), nil
	default:
		return nil, nil
	}
}

func cylErrorFromCode(code C.CylError) error {
	if code == C.CYL_OK {
		return nil
	}
	msg := ""
	if cm := C.cyl_last_error_message(); cm != nil {
		msg = C.GoString(cm)
	}
	return fmt.Errorf("cypherlite error (%d): %s", int(code), msg)
}

// Only used on a private .tmp database. Atomic publication still requires
// validation and rename: an FFI rollback need not undo storage changes.
func (db *CylDB) BeginImport() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var code C.CylError
	if db.ptr == nil || db.tx != nil {
		return fmt.Errorf("cypherlite: cannot begin import")
	}
	db.tx = C.cyl_tx_begin(db.ptr, &code)
	if db.tx == nil {
		return cylErrorFromCode(code)
	}
	return nil
}
func (db *CylDB) CommitImport() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var code C.CylError
	if db.ptr == nil || db.tx == nil {
		return fmt.Errorf("cypherlite: no active import")
	}
	C.cyl_tx_commit(db.tx, &code)
	db.tx = nil
	return cylErrorFromCode(code)
}
