package database

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// Column names come from `db:"..."` struct tags, so a table's columns are
// defined once, on the struct. Fields without a tag (or with `db:"-"`) are
// ignored; embedded structs are flattened, like pgx.RowToStructByName does.

// maxParams is PostgreSQL's limit on parameters in one statement.
const maxParams = 65535

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// field is one tagged struct field: its column and where to find it.
type field struct {
	column string
	index  []int
}

func fieldsOf(t reflect.Type) []field {
	var fields []field
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			for _, sub := range fieldsOf(f.Type) {
				sub.index = append([]int{i}, sub.index...)
				fields = append(fields, sub)
			}
			continue
		}
		tag := f.Tag.Get("db")
		if tag == "" || tag == "-" || !f.IsExported() {
			continue
		}
		fields = append(fields, field{column: tag, index: []int{i}})
	}
	return fields
}

func fieldsFor[T any]() []field {
	return fieldsOf(reflect.TypeOf((*T)(nil)).Elem())
}

// columnList returns the tagged columns of T, comma separated, for SELECT
// and RETURNING clauses.
func columnList[T any]() string {
	fields := fieldsFor[T]()
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = f.column
	}
	return strings.Join(cols, ", ")
}

// qualifiedColumnList is columnList with every column prefixed by a table
// alias ("sc.id, sc.place_id, ..."), for queries with joins.
func qualifiedColumnList[T any](alias string) string {
	fields := fieldsFor[T]()
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = alias + "." + f.column
	}
	return strings.Join(cols, ", ")
}

// setClause returns "col_a = $n, col_b = $n+1, ..." for the tagged fields of v
// (an UPDATE's SET list), with the matching arguments. firstParam is the
// number of the first placeholder.
func setClause[T any](v T, firstParam int) (string, []any) {
	fields := fieldsFor[T]()
	rv := reflect.ValueOf(v)
	parts := make([]string, len(fields))
	args := make([]any, len(fields))
	for i, f := range fields {
		parts[i] = fmt.Sprintf("%s = $%d", f.column, firstParam+i)
		args[i] = rv.FieldByIndex(f.index).Interface()
	}
	return strings.Join(parts, ", "), args
}

// conflictClause builds the ON CONFLICT part of an insert from its columns.
type conflictClause func(columns []string) string

// doNothing keeps existing rows: ON CONFLICT DO NOTHING.
func doNothing(columns []string) string {
	return "ON CONFLICT DO NOTHING"
}

// upsert overwrites every column of an existing row with the same key.
func upsert(key string) conflictClause {
	return func(columns []string) string {
		return "ON CONFLICT (" + key + ") DO UPDATE SET (" + strings.Join(columns, ", ") +
			") = (EXCLUDED." + strings.Join(columns, ", EXCLUDED.") + ")"
	}
}

// upsertExcept is upsert, but keeps the given columns of an existing row.
func upsertExcept(key string, keep ...string) conflictClause {
	return func(columns []string) string {
		return upsert(key)(slices.DeleteFunc(slices.Clone(columns), func(c string) bool {
			return slices.Contains(keep, c)
		}))
	}
}

// onConflict is for conflicts that need their own SQL: ON CONFLICT <sql>.
func onConflict(sql string) conflictClause {
	return func([]string) string { return "ON CONFLICT " + sql }
}

// insertRows inserts rows into table with parameterized multi-row INSERTs,
// split so no statement exceeds PostgreSQL's parameter limit.
func insertRows[T any](ctx context.Context, db execer, table string, rows []T, onConflict conflictClause) error {
	if len(rows) == 0 {
		return nil
	}
	fields := fieldsFor[T]()
	if len(fields) == 0 {
		return fmt.Errorf("insert into %s: %T has no db-tagged fields", table, rows[0])
	}
	columns := make([]string, len(fields))
	for i, f := range fields {
		columns[i] = f.column
	}
	perStatement := maxParams / len(columns)

	for start := 0; start < len(rows); start += perStatement {
		end := min(start+perStatement, len(rows))
		chunk := rows[start:end]

		var sb strings.Builder
		sb.WriteString("INSERT INTO " + table + " (" + strings.Join(columns, ", ") + ") VALUES ")
		args := make([]any, 0, len(chunk)*len(columns))
		for r, row := range chunk {
			if r > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString("(")
			v := reflect.ValueOf(row)
			for c, f := range fields {
				if c > 0 {
					sb.WriteString(", ")
				}
				args = append(args, v.FieldByIndex(f.index).Interface())
				fmt.Fprintf(&sb, "$%d", len(args))
			}
			sb.WriteString(")")
		}
		if onConflict != nil {
			sb.WriteString(" " + onConflict(columns))
		}

		if _, err := db.Exec(ctx, sb.String(), args...); err != nil {
			return fmt.Errorf("insert into %s: %w", table, err)
		}
	}
	return nil
}
