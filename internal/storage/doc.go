// Package storage keeps key/value data on one node.
//
// Course module 1. Start with a map guarded by sync.RWMutex. Then add a
// write-ahead log (WAL) so that data survives a restart. Later you can try an
// append-only log with compaction (Bitcask) or an LSM tree (DDIA chapter 3).
package storage
