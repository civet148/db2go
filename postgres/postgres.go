package postgres

import (
	"fmt"
	"strings"

	"github.com/civet148/db2go/internal/pgddl"
	"github.com/civet148/db2go/schema"
	"github.com/civet148/log"
	"github.com/civet148/sqlca/v2"
)

type ExporterPostgres struct {
	Cmd    *schema.CmdFlags
	Engine *sqlca.Engine
}

func init() {
	schema.Register(schema.SCHEME_POSTGRES, NewExporterPostgres)
}

func NewExporterPostgres(cmd *schema.CmdFlags, e *sqlca.Engine) schema.Exporter {
	return &ExporterPostgres{
		Cmd:    cmd,
		Engine: e,
	}
}

func (m *ExporterPostgres) GetCmd() *schema.CmdFlags {
	return m.Cmd
}

func (m *ExporterPostgres) ExportGo() (err error) {
	return schema.ExportGoSchema(m)
}

func (m *ExporterPostgres) ExportProto() (err error) {
	return schema.ExportProtoSchema(m)
}

func (m *ExporterPostgres) QueryTableSchemas() ([]*schema.TableSchema, error) {
	var strQuery string
	var tableNames []string
	cmd := m.GetCmd()
	if cmd.Database == "" {
		return nil, fmt.Errorf("no database selected")
	}
	db := m.Cmd.Engine
	if len(cmd.Tables) == 0 {
		var rows int64
		var err error
		strQuery = `SELECT c.relname AS table_name
			FROM pg_class c
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind IN ('r', 'p')
			  AND n.nspname = current_schema()
			  AND LEFT(c.relname, 3) <> 'pg_'
			  AND LEFT(c.relname, 4) <> 'sql_'
			ORDER BY c.relname`
		if rows, err = db.Model(&cmd.Tables).QueryRaw(strQuery); err != nil {
			log.Errorf(err.Error())
			return nil, err
		}
		if rows == 0 {
			return nil, fmt.Errorf("no table in database [%v]", cmd.Database)
		}
	}

	for _, v := range cmd.Tables {
		if v == "" || v[0] == '-' {
			continue
		}
		tableNames = append(tableNames, v)
	}
	if len(tableNames) == 0 {
		return nil, fmt.Errorf("no table selected in database [%v]", cmd.Database)
	}

	placeholders := make([]string, len(tableNames))
	args := make([]interface{}, 0, len(tableNames)+1)
	args = append(args, cmd.Database)
	for i, name := range tableNames {
		placeholders[i] = "'%s'"
		args = append(args, name)
	}

	strQuery = `SELECT '%s' AS table_schema,
			n.nspname AS schema_name,
			c.relname AS table_name,
			CAST(COALESCE(obj_description(c.oid, 'pg_class'), '') AS VARCHAR) AS table_comment
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p')
		  AND n.nspname = current_schema()
		  AND LEFT(c.relname, 3) <> 'pg_'
		  AND LEFT(c.relname, 4) <> 'sql_'
		  AND c.relname IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY c.relname`
	var schemas []*schema.TableSchema
	_, err := db.Model(&schemas).QueryRaw(strQuery, args...)
	if err != nil {
		log.Errorf("%s", err)
		return nil, err
	}
	return schemas, nil
}

func (m *ExporterPostgres) QueryTableColumns(table *schema.TableSchema) (err error) {
	db := m.Cmd.Engine
	schemaName := getSchemaName(table)
	_, err = db.Model(&table.Columns).QueryRaw(`SELECT c.relname AS table_name,
		a.attname AS column_name,
		format_type(a.atttypid, a.atttypmod) AS data_type,
		format_type(a.atttypid, a.atttypmod) AS column_type,
		COALESCE(pg_get_expr(d.adbin, d.adrelid), '') AS column_default,
		CASE WHEN EXISTS (
			SELECT 1 FROM pg_constraint con
			WHERE con.conrelid = c.oid
			  AND con.contype = 'p'
			  AND a.attnum = ANY(con.conkey)
		) THEN 'PRI' ELSE '' END AS column_key,
		CASE WHEN a.attidentity IN ('a', 'd')
		          OR COALESCE(pg_get_expr(d.adbin, d.adrelid), '') LIKE 'nextval(%%'
		    THEN 'auto_increment' ELSE '' END AS extra,
		COALESCE(col_description(a.attrelid, a.attnum), '') AS column_comment,
		CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable
	FROM pg_class c
	JOIN pg_namespace n ON n.oid = c.relnamespace
	JOIN pg_attribute a ON a.attrelid = c.oid
	LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
	WHERE n.nspname = COALESCE(NULLIF('%s', ''), current_schema())
	  AND c.relname = '%s'
	  AND c.relkind IN ('r', 'p')
	  AND a.attnum > 0
	  AND NOT a.attisdropped
	ORDER BY a.attnum`, schemaName, table.TableName)

	if err != nil {
		log.Error(err.Error())
		return
	}
	schema.HandleCommentCRLF(table)
	return schema.ConvertPostgresColumnType(table)
}

func (m *ExporterPostgres) QueryTableIndexes(table *schema.TableSchema) (err error) {
	db := m.Cmd.Engine
	schemaName := getSchemaName(table)
	// 仅导出 GORM index/uniqueIndex 标签可完整表达的有效 btree 索引：
	// 跳过部分索引、表达式索引和非 btree 索引，INCLUDE 列通过 indnkeyatts 排除。
	_, err = db.Model(&table.Indexes).QueryRaw(`SELECT
		n.nspname AS db_name,
		t.relname AS table_name,
		i.relname AS index_name,
		a.attname AS column_name,
		k.ord AS seq_in_index,
		am.amname AS index_type,
		NOT ix.indisunique AS non_unique,
		COALESCE(obj_description(i.oid, 'pg_class'), '') AS index_comment,
		ix.indisprimary AS is_primary
	FROM pg_index ix
	JOIN pg_class t ON t.oid = ix.indrelid
	JOIN pg_class i ON i.oid = ix.indexrelid
	JOIN pg_namespace n ON n.oid = t.relnamespace
	JOIN pg_am am ON i.relam = am.oid
	CROSS JOIN LATERAL unnest(ix.indkey) WITH ORDINALITY AS k(attnum, ord)
	JOIN pg_attribute a ON a.attrelid = t.oid
		AND a.attnum = k.attnum
		AND a.attnum > 0
		AND NOT a.attisdropped
	WHERE n.nspname = COALESCE(NULLIF('%s', ''), current_schema())
	  AND t.relname = '%s'
	  AND am.amname = 'btree'
	  AND ix.indisvalid
	  AND ix.indpred IS NULL
	  AND k.ord <= ix.indnkeyatts
	  AND NOT EXISTS (
	      SELECT 1 FROM unnest(ix.indkey) AS e(attnum) WHERE e.attnum = 0
	  )
	ORDER BY index_name, k.ord`, schemaName, table.TableName)
	if err != nil {
		log.Error(err.Error())
		return
	}
	return nil
}

func (m *ExporterPostgres) QueryCreateDatabaseDDL() (*schema.CreateDatabaseDDL, error) {
	cmd := m.GetCmd()
	if cmd == nil || strings.TrimSpace(cmd.Database) == "" {
		return nil, fmt.Errorf("no database selected")
	}
	return &schema.CreateDatabaseDDL{
		Database:       cmd.Database,
		CreateSQL:      pgddl.CreateDatabaseSQL(cmd.Database),
		UseDatabaseSQL: fmt.Sprintf(`\connect %s`, schema.QuotePostgresIdentifier(cmd.Database)),
	}, nil
}

func (m *ExporterPostgres) QueryTableCreateSQL(table *schema.TableSchema) error {
	if table == nil {
		return fmt.Errorf("table is nil")
	}
	if len(table.Columns) == 0 {
		if err := m.QueryTableColumns(table); err != nil {
			return err
		}
	}
	strSQL, err := pgddl.BuildTableCreateSQL(m.Cmd.Engine, table)
	if err != nil {
		return log.Errorf("build table [%s] create SQL error [%s]", table.TableName, err.Error())
	}
	table.TableCreateSQL = strSQL
	return nil
}

func getSchemaName(table *schema.TableSchema) string {
	return table.SchemaName
}
