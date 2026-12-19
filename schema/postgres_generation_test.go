package schema

import (
	"os"
	"strings"
	"testing"
)

func TestNormalizePostgresDataType(t *testing.T) {
	cases := map[string]string{
		"bigint":                      DB_COLUMN_TYPE_BIGINT,
		"integer":                     DB_COLUMN_TYPE_INTEGER,
		"smallint":                    DB_COLUMN_TYPE_SMALLINT,
		"boolean":                     DB_COLUMN_TYPE_BOOLEAN,
		"character varying(32)":       DB_COLUMN_TYPE_VARCHAR,
		"character(10)":               DB_COLUMN_TYPE_CHAR,
		"timestamp without time zone": DB_COLUMN_TYPE_TIMESTAMP,
		"timestamp(6) with time zone": DB_COLUMN_TYPE_TIMESTAMP,
		"time without time zone":      DB_COLUMN_TYPE_TIME,
		"double precision":            DB_COLUMN_TYPE_DOUBLE,
		"numeric":                     DB_COLUMN_TYPE_DECIMAL,
		"numeric(16,2)":               DB_COLUMN_TYPE_DECIMAL,
		"decimal(10,3)":               DB_COLUMN_TYPE_DECIMAL,
		"json":                        DB_COLUMN_TYPE_JSON,
		"jsonb":                       DB_COLUMN_TYPE_JSONB,
		"integer[]":                   DB_COLUMN_TYPE_TEXT,
		"uuid":                        DB_COLUMN_TYPE_TEXT,
		"my_enum":                     DB_COLUMN_TYPE_TEXT,
	}
	for raw, want := range cases {
		if got := normalizePostgresDataType(raw); got != want {
			t.Errorf("normalizePostgresDataType(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestConvertPostgresColumnTypeKeepsRawColumnType(t *testing.T) {
	table := &TableSchema{
		Columns: []TableColumn{
			{Name: "id", DataType: "bigint"},
			{Name: "created_at", DataType: "timestamp without time zone"},
			{Name: "amount", DataType: "numeric(16,2)"},
			{Name: "extra", DataType: "jsonb"},
		},
	}
	if err := ConvertPostgresColumnType(table); err != nil {
		t.Fatal(err)
	}
	want := []string{"bigint", "timestamp", "decimal", "jsonb"}
	for i, col := range table.Columns {
		if col.DataType != want[i] {
			t.Errorf("column %s DataType = %q, want %q", col.Name, col.DataType, want[i])
		}
		if col.ColumnType == "" {
			t.Errorf("column %s ColumnType lost", col.Name)
		}
	}
	if table.Columns[1].ColumnType != "timestamp without time zone" {
		t.Errorf("ColumnType = %q, want raw type", table.Columns[1].ColumnType)
	}
	if table.Columns[2].ColumnType != "numeric(16,2)" {
		t.Errorf("ColumnType = %q, want raw type", table.Columns[2].ColumnType)
	}
}

func TestGetGoColumnTypePostgres(t *testing.T) {
	cmd := &CmdFlags{}
	table := &TableSchema{TableName: "users"}
	ts := TableColumn{Name: "created_at", DataType: DB_COLUMN_TYPE_TIMESTAMP, ColumnType: "timestamp without time zone", IsNullable: "YES"}
	if got, _ := GetGoColumnType(cmd, table, ts, false); got != "*time.Time" {
		t.Errorf("nullable timestamp Go type = %q, want *time.Time", got)
	}
	amount := TableColumn{Name: "amount", DataType: DB_COLUMN_TYPE_DECIMAL, ColumnType: "numeric(16,2)"}
	if got, isDec := GetGoColumnType(cmd, table, amount, true); got != "sqlca.Decimal" || !isDec {
		t.Errorf("decimal Go type with enableDecimal = %q, isDecimal=%v", got, isDec)
	}
}

func TestNormalizeGormDefaultValue(t *testing.T) {
	cases := map[string]string{
		"0":                                 "0",
		"0.000":                             "0.000",
		"CURRENT_TIMESTAMP":                 "CURRENT_TIMESTAMP",
		"now()":                             "now()",
		"'0'::integer":                      "0",
		"'-1'::bigint":                      "-1",
		"'0.000'::numeric":                  "0.000",
		"'active'::character varying":       "active",
		"'O''Brien'::character varying":     "O'Brien",
		"'{}'::jsonb":                       "{}",
		"nextval('users_id_seq'::regclass)": "",
		"NULL::character varying":           "",
		"NULL":                              "",
		"(0)::numeric":                      "",
		"'bad;value'::character varying":    "",
		"'bad\"value'::character varying":   "",
	}
	for raw, want := range cases {
		if got := NormalizeGormDefaultValue(raw); got != want {
			t.Errorf("NormalizeGormDefaultValue(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestPostgresGormTags(t *testing.T) {
	cmd := &CmdFlags{ExtraTags: []string{"gorm"}}
	table := &TableSchema{
		TableName: "users",
		Indexes: []TableIndex{
			{IndexName: "users_pkey", ColumnName: "id", SeqInIndex: 1, NonUnique: false, IsPrimary: true},
			{IndexName: "idx_users_user_name", ColumnName: "user_name", SeqInIndex: 1, NonUnique: false},
			{IndexName: "idx_users_left_val", ColumnName: "left_val", SeqInIndex: 1, NonUnique: true},
			{IndexName: "users_pkey", ColumnName: "tenant_id", SeqInIndex: 2, NonUnique: false, IsPrimary: true},
		},
	}

	cases := []struct {
		name     string
		col      TableColumn
		contains []string
		excludes []string
	}{
		{
			name: "serial primary key",
			col: TableColumn{
				Name: "id", DataType: DB_COLUMN_TYPE_BIGINT, ColumnType: "bigint",
				ColumnKey: "PRI", Extra: "auto_increment", IsNullable: "NO",
			},
			contains: []string{"column:id;", "primaryKey;", "autoIncrement;"},
		},
		{
			name: "uuid primary key should not auto increment",
			col: TableColumn{
				Name: "uuid", DataType: "text", ColumnType: "uuid",
				ColumnKey: "PRI", IsNullable: "NO", ColumnDefault: "gen_random_uuid()",
			},
			contains: []string{"column:uuid;", "primaryKey;"},
			excludes: []string{"autoIncrement;"},
		},
		{
			name: "timestamp nullable created_at",
			col: TableColumn{
				Name: "created_at", DataType: DB_COLUMN_TYPE_TIMESTAMP, ColumnType: "timestamp without time zone",
				ColumnDefault: "CURRENT_TIMESTAMP", IsNullable: "NO",
			},
			contains: []string{"type:timestamp without time zone;", "autoCreateTime;", "default:CURRENT_TIMESTAMP;", "not null;"},
			excludes: []string{";null;"},
		},
		{
			name: "nullable varchar unique",
			col: TableColumn{
				Name: "user_name", DataType: DB_COLUMN_TYPE_VARCHAR, ColumnType: "character varying(32)",
				IsNullable: "YES",
			},
			contains: []string{"type:character varying(32);", "uniqueIndex:idx_users_user_name,priority:1;", "null;"},
			excludes: []string{"not null;"},
		},
		{
			name: "jsonb nullable",
			col: TableColumn{
				Name: "extra_data", DataType: DB_COLUMN_TYPE_JSONB, ColumnType: "jsonb",
				IsNullable: "YES",
			},
			contains: []string{"type:jsonb;", "serializer:json;", "null;"},
		},
		{
			name: "numeric with cast default",
			col: TableColumn{
				Name: "state", DataType: DB_COLUMN_TYPE_DECIMAL, ColumnType: "numeric(10,2)",
				ColumnDefault: "'0'::numeric", IsNullable: "YES",
			},
			contains: []string{"type:numeric(10,2);", "default:0;", "null;"},
			excludes: []string{"default:'0'::numeric"},
		},
		{
			name: "composite primary key non-id column",
			col: TableColumn{
				Name: "tenant_id", DataType: DB_COLUMN_TYPE_BIGINT, ColumnType: "bigint",
				ColumnKey: "PRI", IsNullable: "NO",
			},
			contains: []string{"column:tenant_id;", "primaryKey;", "not null;"},
			excludes: []string{"primarykey;", "uniqueIndex", "index:"},
		},
		{
			name: "primary key arbitrary column name",
			col: TableColumn{
				Name: "user_id", DataType: DB_COLUMN_TYPE_BIGINT, ColumnType: "bigint",
				ColumnKey: "PRI", IsNullable: "NO",
			},
			contains: []string{"column:user_id;", "primaryKey;", "not null;"},
			excludes: []string{"autoIncrement;"},
		},
		{
			name: "identity primary key",
			col: TableColumn{
				Name: "seq_no", DataType: DB_COLUMN_TYPE_BIGINT, ColumnType: "bigint",
				ColumnKey: "PRI", Extra: "auto_increment", IsNullable: "NO",
			},
			contains: []string{"primaryKey;", "autoIncrement;", "not null;"},
		},
		{
			name: "empty column type does not emit empty type tag",
			col: TableColumn{
				Name: "name", DataType: DB_COLUMN_TYPE_TEXT, IsNullable: "YES",
			},
			contains: []string{"column:name;", "null;"},
			excludes: []string{"type:;", "not null;"},
		},
		{
			name: "nullable indexed bigint",
			col: TableColumn{
				Name: "left_val", DataType: DB_COLUMN_TYPE_BIGINT, ColumnType: "bigint",
				IsNullable: "YES",
			},
			contains: []string{"index:idx_users_left_val,priority:1;", "null;"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tag := buildColumnTags(cmd, table, tc.col)
			for _, s := range tc.contains {
				if !strings.Contains(tag, s) {
					t.Errorf("tag %q does not contain %q", tag, s)
				}
			}
			for _, s := range tc.excludes {
				if strings.Contains(tag, s) {
					t.Errorf("tag %q should not contain %q", tag, s)
				}
			}
		})
	}
}

func TestExportToSqlFilePostgres(t *testing.T) {
	dir := t.TempDir()
	out := dir + "/schema.sql"
	cmd := &CmdFlags{Scheme: SCHEME_POSTGRES, Database: "app_db", ExportDDL: out}
	ddl := &CreateDatabaseDDL{
		Database:       "app_db",
		CreateSQL:      `CREATE DATABASE "app_db"`,
		UseDatabaseSQL: `\connect "app_db"`,
	}
	tables := []*TableSchema{
		{TableName: "users", TableCreateSQL: "CREATE TABLE \"public\".\"users\" (\n    \"id\" bigserial NOT NULL\n)"},
	}
	if err := ExportToSqlFile(cmd, ddl, tables); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	got := string(content)
	for _, want := range []string{`CREATE DATABASE "app_db";`, `\connect "app_db"`, `CREATE TABLE "public"."users"`} {
		if !strings.Contains(got, want) {
			t.Errorf("SQL file does not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "USE ") || strings.Contains(got, "`") {
		t.Errorf("PostgreSQL SQL file should not contain MySQL USE/backticks:\n%s", got)
	}
}

func TestGetGormIndexesPrimary(t *testing.T) {
	table := TableSchema{
		Indexes: []TableIndex{
			{IndexName: "users_pkey", ColumnName: "tenant_id", SeqInIndex: 1, IsPrimary: true},
		},
	}
	got, ok := table.GetGormIndexes("tenant_id")
	if !ok || got != "primarykey" {
		t.Fatalf("GetGormIndexes = %q, %v; want primarykey, true", got, ok)
	}
	if got, ok = table.getGormIndexes("tenant_id", false); ok || got != "" {
		t.Fatalf("getGormIndexes(includePrimary=false) = %q, %v; want empty, false", got, ok)
	}
}

func TestIsPrimaryKeyAndAutoIncrement(t *testing.T) {
	if !(TableColumn{Name: "tenant_id", ColumnKey: "PRI"}).IsPrimaryKey() {
		t.Fatal("tenant_id with column_key PRI should be primary key")
	}
	if (TableColumn{Name: "id"}).IsPrimaryKey() {
		t.Fatal("non primary key should not be primary key")
	}
	if !(TableColumn{Name: "id", Extra: "auto_increment"}).IsAutoIncrement() {
		t.Fatal("MySQL auto_increment should be auto increment")
	}
	if !(TableColumn{Name: "id", Extra: "identity"}).IsAutoIncrement() {
		t.Fatal("identity column should be auto increment")
	}
	if !(TableColumn{Name: "id", ColumnDefault: "nextval('users_id_seq'::regclass)"}).IsAutoIncrement() {
		t.Fatal("nextval default should be auto increment")
	}
	if (TableColumn{Name: "id", ColumnDefault: "gen_random_uuid()"}).IsAutoIncrement() {
		t.Fatal("uuid default should not be auto increment")
	}
}
