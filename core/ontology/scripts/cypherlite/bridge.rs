// Compiled in a private copy of the pinned upstream FFI crate. The public
// open functions don't expose SyncMode, and strings don't carry lengths.
use crate::db::CylDb;
use crate::error::{c_str_to_str, set_error, set_ok, CylError};
use crate::query::CylResult;
use cypherlite_core::{DatabaseConfig, SyncMode};
use cypherlite_query::{CypherLite, Value};
use std::sync::{atomic::AtomicBool, Mutex};

/// # Safety
/// Only for disposable, isolated graph files. Same arguments and ownership
/// as cyl_db_open. Persistent projections always call the upstream open.
#[no_mangle]
pub unsafe extern "C" fn cognitive_open_projection(
    path: *const libc::c_char,
    error: *mut CylError,
) -> *mut CylDb {
    let Some(path) = c_str_to_str(path, "path", error) else {
        return std::ptr::null_mut();
    };
    match CypherLite::open(DatabaseConfig {
        path: path.into(),
        wal_sync_mode: SyncMode::Normal,
        ..Default::default()
    }) {
        Ok(db) => {
            set_ok(error);
            Box::into_raw(Box::new(CylDb {
                inner: Mutex::new(db),
                in_transaction: AtomicBool::new(false),
            }))
        }
        Err(e) => {
            set_error(&e, error);
            std::ptr::null_mut()
        }
    }
}

/// # Safety
/// Caller holds a live result and copies the borrowed string before freeing it.
/// Rust strings can be empty and are not guaranteed to be NUL-terminated.
#[no_mangle]
pub unsafe extern "C" fn cognitive_string_cell(
    result: *const CylResult,
    row: u64,
    col: u32,
    len: *mut usize,
) -> *const libc::c_char {
    let data = &(*result).inner;
    let value = data.columns.get(col as usize)
        .and_then(|key| data.rows.get(row as usize)?.get(key));
    if let Some(Value::String(s)) = value {
        *len = s.len();
        return s.as_ptr().cast();
    }
    std::ptr::null()
}
