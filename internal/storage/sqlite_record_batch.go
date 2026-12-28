package storage

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"strings"
)

// Keep each statement below even SQLite's legacy 999-variable limit. Bound
// the JSON buffer too, allowing a single large record to occupy its own batch.
const sqliteRecordBatchSize = 128
const sqliteRecordBatchBytes = 1 << 20

type sqliteRecordBatch struct {
	org     *OrgState
	tx      *sql.Tx
	stmt    *sql.Stmt
	json    bytes.Buffer
	encoder *json.Encoder
	args    []any
}

func newSQLiteRecordBatch(tx *sql.Tx, size int) *sqliteRecordBatch {
	batch := &sqliteRecordBatch{tx: tx, args: make([]any, 0, 3*size)}
	batch.encoder = json.NewEncoder(&batch.json)
	return batch
}

func (batch *sqliteRecordBatch) add(name string, id ID, record Record) error {
	start := batch.json.Len()
	if err := batch.encoder.Encode(batch.org.sqliteRecordValue(record)); err != nil {
		return err
	}
	raw := batch.json.Bytes()
	// Encode appends a newline that Marshal did not store.
	batch.args = append(batch.args, name, string(id), raw[start:len(raw)-1])
	if len(batch.args) == cap(batch.args) || batch.json.Len() >= sqliteRecordBatchBytes {
		return batch.flush()
	}
	return nil
}

func (batch *sqliteRecordBatch) flush() error {
	if len(batch.args) == 0 {
		return nil
	}
	count := len(batch.args) / 3
	query := func() string {
		return `insert into records(object_name, id, record_json) values (?, ?, ?)` +
			strings.Repeat(`, (?, ?, ?)`, count-1)
	}
	var err error
	if len(batch.args) == cap(batch.args) {
		if batch.stmt == nil {
			batch.stmt, err = batch.tx.Prepare(query())
			if err != nil {
				return err
			}
		}
		_, err = batch.stmt.Exec(batch.args...)
	} else {
		_, err = batch.tx.Exec(query(), batch.args...)
	}
	clear(batch.args)
	batch.args = batch.args[:0]
	batch.json.Reset()
	return err
}

func (batch *sqliteRecordBatch) close() {
	if batch.stmt != nil {
		batch.stmt.Close()
	}
}
