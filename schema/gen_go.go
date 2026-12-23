package schema

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"text/template"
)

const (
	TableNamePrefix = "TableName"
)

//go:embed templates/go_model.tmpl
var goModelTmpl string

type ColumnTmplData struct {
	ConstName  string
	ColumnName string
	GoName     string
	GoType     string
	Tags       string
	Comment    string
}

type GoFileTmplData struct {
	PackageName    string
	TableNameConst string
	DatabaseName   string
	TableName      string
	TableComment   string
	StructName     string
	ImportPackages []string
	ImportVer      string
	Columns        []ColumnTmplData
	DisableGetter  bool
	EnableSetter   bool
}

func (t *TableSchema) ExportTableSchema(cmd *CmdFlags) (err error) {
	if IsInSlice(t.TableName, cmd.ExcludeTables) {
		return nil
	}
	t.InitPackage(cmd)

	if err = MakeDir(cmd.OutDir); err != nil {
		return err
	}

	t.OutDir = cmd.OutDir

	if cmd.PackageName == "" {
		cmd.PackageName = t.SchemeName
		if strings.LastIndex(cmd.OutDir, fmt.Sprintf("%v", os.PathSeparator)) == -1 {
			t.SchemeDir = fmt.Sprintf("%v/%v", cmd.OutDir, cmd.PackageName)
		} else {
			t.SchemeDir = fmt.Sprintf("%v%v", cmd.OutDir, cmd.PackageName)
		}
	} else {
		t.SchemeDir = fmt.Sprintf("%v/%v", cmd.OutDir, cmd.PackageName)
	}

	if err = MakeDir(t.SchemeDir); err != nil {
		return err
	}

	t.OutFilePath = fmt.Sprintf("%v/%v.go", t.SchemeDir, t.TableName)
	if err = t.exportModels(cmd); err != nil {
		return err
	}
	return nil
}

func (t *TableSchema) isWithoutColumn(cmd *CmdFlags, column string) bool {
	return cmd.IsIgnoreColumn(t.TableName, column)
}

func (t *TableSchema) exportModels(cmd *CmdFlags) error {
	t.TableNameCamelCase = BigCamelCase(t.TableName)
	t.TableComment = ReplaceCRLF(t.TableComment)
	t.StructName = TableNameToStructName(t.TableNameCamelCase)
	t.StructDAO = t.StructName
	for i, v := range t.Columns {
		t.Columns[i].Comment = ReplaceCRLF(v.Comment)
	}

	var importPkgs []string
	for k := range t.ImportPackages {
		importPkgs = append(importPkgs, k)
	}

	specTypes := getImportSpecTypes(cmd, t)
	for _, st := range specTypes {
		if t.TableName != st.Table && st.Table != TABLE_ALL {
			continue
		}
		for _, v := range st.Package {
			if !contains(importPkgs, v) {
				importPkgs = append(importPkgs, v)
			}
		}
	}

	var importSqlcaV3 string
	if haveDecimal(cmd, t, t.Columns, cmd.EnableDecimal) {
		importSqlcaV3 = IMPORT_SQLCA_V3
	}

	var cols []ColumnTmplData
	for _, col := range t.Columns {
		if t.isWithoutColumn(cmd, col.Name) {
			continue
		}
		cols = append(cols, buildColumnTmplData(cmd, t, col))
	}

	data := GoFileTmplData{
		PackageName:    cmd.PackageName,
		TableNameConst: fmt.Sprintf("%s%v", TableNamePrefix, t.TableNameCamelCase),
		DatabaseName:   t.SchemeName,
		TableName:      t.TableName,
		TableComment:   t.TableComment,
		StructName:     t.StructName,
		ImportPackages: importPkgs,
		ImportVer:      importSqlcaV3,
		Columns:        cols,
		DisableGetter:  cmd.DisableGetter,
		EnableSetter:   cmd.EnableSetter,
	}

	tmpl := template.Must(template.New("go_model").Parse(goModelTmpl))
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("execute go template error: %w", err)
	}

	return writeToFile(t.OutFilePath, buf.String(), false)
}

func buildColumnTmplData(cmd *CmdFlags, table *TableSchema, col TableColumn) ColumnTmplData {
	strColName := BigCamelCase(col.Name)
	strColType, _ := GetGoColumnType(cmd, table, col, cmd.EnableDecimal)
	tags := buildColumnTags(cmd, table, col)

	col.GoName = strColName

	return ColumnTmplData{
		ConstName:  fmt.Sprintf("%s%s_%s", BigCamelCase(table.TableName), "Column", strColName),
		ColumnName: col.Name,
		GoName:     strColName,
		GoType:     strColType,
		Tags:       tags,
		Comment:    col.Comment,
	}
}

func buildColumnTags(cmd *CmdFlags, table *TableSchema, col TableColumn) string {
	var tagValues []string

	var strJsonValue = col.Name
	if cmd.JsonStyle == JSON_STYLE_SMALL_CAMELCASE {
		strJsonValue = SmallCamelCase(col.Name)
	} else if cmd.JsonStyle == JSON_STYLE_BIG_CAMELCASE {
		strJsonValue = BigCamelCase(col.Name)
	}
	if cmd.HasJson() {
		tagValues = append(tagValues, fmt.Sprintf(`json:"%v"`, strJsonValue))
	}
	if !cmd.HasGorm() {
		tagValues = append(tagValues, fmt.Sprintf(`db:"%v"`, col.Name))
	}

	for _, t := range cmd.ExtraTags {
		tv := col.Name
		if t == "bson" && tv == "id" {
			tv = "_id"
		} else if t == "gorm" {
			parts := []string{fmt.Sprintf("column:%s", tv)}
			if strings.TrimSpace(col.ColumnType) != "" {
				parts = append(parts, fmt.Sprintf("type:%s", col.ColumnType))
			}
			if col.IsPrimaryKey() {
				parts = append(parts, "primaryKey")
			}
			if col.IsAutoIncrement() {
				parts = append(parts, "autoIncrement")
			}
			if col.IsCreateTime() {
				parts = append(parts, "autoCreateTime")
			} else if col.IsUpdateTime() {
				parts = append(parts, "autoUpdateTime")
			}
			if col.IsJsonType() {
				parts = append(parts, "serializer:json")
			}
			if index, ok := table.getGormIndexes(col.Name, false); ok {
				parts = append(parts, index)
			}
			if defaultValue := NormalizeGormDefaultValue(col.ColumnDefault); defaultValue != "" {
				parts = append(parts, fmt.Sprintf("default:%s", defaultValue))
			}
			if col.IsNullable == "YES" {
				parts = append(parts, "null")
			} else {
				parts = append(parts, "not null")
			}
			if col.Comment != "" {
				parts = append(parts, fmt.Sprintf("comment:%s", handleColumnComment(col.Comment)))
			}
			tv = strings.Join(parts, ";") + ";"
		}
		tagValues = append(tagValues, fmt.Sprintf(`%v:"%v"`, t, tv))
	}

	for _, t := range cmd.TagTypes {
		if t.Column != col.Name {
			continue
		}
		if t.Table == table.TableName || t.Table == TABLE_ALL {
			tv := t.TagValue
			if strings.Contains(tv, "\"") {
				tv = strings.ReplaceAll(tv, "\"", "")
			}
			tagValues = append(tagValues, fmt.Sprintf(`%v:"%v"`, t.TagName, tv))
		}
	}

	if IsInSlice(col.Name, cmd.ReadOnly) {
		tagValues = append(tagValues, fmt.Sprintf(`%v:"%v"`, TAG_NAME_SQLCA, TAG_VALUE_READ_ONLY))
	} else if col.IsNullable == "YES" {
		tagValues = append(tagValues, fmt.Sprintf(`%v:"%v"`, TAG_NAME_SQLCA, TAG_VALUE_IS_NULL))
	}

	return strings.Join(tagValues, " ")
}

func getImportSpecTypes(cmd *CmdFlags, table *TableSchema) (specTypes []*SpecType) {
	for _, col := range table.Columns {
		for _, st := range cmd.SpecTypes {
			if col.Name == st.Column {
				specTypes = append(specTypes, st)
			}
		}
	}
	return
}

func haveDecimal(cmd *CmdFlags, table *TableSchema, TableCols []TableColumn, enableDecimal bool) (ok bool) {
	for _, v := range TableCols {
		_, ok = GetGoColumnType(cmd, table, v, enableDecimal)
		if ok {
			break
		}
	}
	return
}

func contains(s []string, e string) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}
