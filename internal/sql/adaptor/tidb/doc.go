// Package tidb implements the sqlx Adaptor, Dialect, and catalog scanner for TiDB.
//
// It registers the "tidb" DSN scheme on import:
//
//	tidb://[user[:password]@][addr]/database[?param1=value1&paramN=valueN]
//
// TiDB speaks the MySQL wire protocol, so connections are backed by
// github.com/go-sql-driver/mysql wrapped with loggingdriver. Open verifies
// SELECT VERSION() contains "tidb" to reject non-TiDB servers early.
//
// Differences from the mysql adaptor:
//   - Columns with AutoRandom render as AUTO_RANDOM instead of AUTO_INCREMENT.
//   - ModifyColumn skips changes when either the current or next column is
//     auto-generated (AUTO_INCREMENT or AUTO_RANDOM).
//   - ScanCatalog inspects information_schema.columns,
//     information_schema.statistics, and information_schema.tables
//     (TIDB_ROW_ID_SHARDING_INFO) to detect AUTO_RANDOM primary keys.
package tidb
