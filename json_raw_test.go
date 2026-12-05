package duckdb

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRawJSONPrecisionAndNestedTypes(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	rows, err := db.Query(`SELECT
		'{"id":9007199254740993,"huge":1e400}'::JSON AS j_scalar,
		['{"id":9007199254740993}'::JSON, 'null'::JSON, NULL::JSON] AS j_list,
		{'p': '{"id":9007199254740993,"huge":1e400}'::JSON} AS j_struct,
		MAP {'k': '{"id":9007199254740993}'::JSON} AS j_map,
		'null'::JSON AS j_null,
		NULL::JSON AS sql_null`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	colTypes, err := rows.ColumnTypes()
	require.NoError(t, err)
	require.Equal(t, "JSON", colTypes[0].DatabaseTypeName())
	require.Equal(t, "JSON[]", colTypes[1].DatabaseTypeName())
	require.Equal(t, `STRUCT("p" JSON)`, colTypes[2].DatabaseTypeName())
	require.Equal(t, "MAP(VARCHAR, JSON)", colTypes[3].DatabaseTypeName())
	require.Equal(t, "JSON", colTypes[4].DatabaseTypeName())
	require.Equal(t, "JSON", colTypes[5].DatabaseTypeName())

	require.True(t, rows.Next())
	var scalar, list, st, mp, jNull, sqlNull any
	require.NoError(t, rows.Scan(&scalar, &list, &st, &mp, &jNull, &sqlNull))

	require.Equal(t, json.RawMessage(`{"id":9007199254740993,"huge":1e400}`), scalar)
	require.Equal(t, []any{json.RawMessage(`{"id":9007199254740993}`), json.RawMessage(`null`), nil}, list)
	require.Equal(t, map[string]any{"p": json.RawMessage(`{"id":9007199254740993,"huge":1e400}`)}, st)
	om, ok := mp.(OrderedMap)
	require.True(t, ok)
	require.Equal(t, []any{"k"}, om.Keys())
	require.Equal(t, []any{json.RawMessage(`{"id":9007199254740993}`)}, om.Values())
	require.Equal(t, json.RawMessage(`null`), jNull)
	require.Nil(t, sqlNull)
}
