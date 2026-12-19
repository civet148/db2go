package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeStructTags(t *testing.T) {
	tests := []struct {
		name string
		base string
		work string
		want string
	}{
		{
			name: "database tag wins and adds missing work tag",
			base: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index:i_user_name;\" sqlca:\"nullable\"`",
			work: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index;\"`",
			want: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index:i_user_name;\" sqlca:\"nullable\"`",
		},
		{
			name: "work only tag is kept",
			base: "`json:\"id\" gorm:\"column:id\"`",
			work: "`json:\"id\" gorm:\"column:id\" validate:\"required\"`",
			want: "`json:\"id\" gorm:\"column:id\" validate:\"required\"`",
		},
		{
			name: "gorm declarations merge and database declaration wins",
			base: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index:i_user_name;\" sqlca:\"nullable\"`",
			work: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(64);index;comment:用户名;\"`",
			want: "`json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index:i_user_name;comment:用户名;\" sqlca:\"nullable\"`",
		},
		{
			name: "gorm declarations merge without trailing semicolon",
			base: "`gorm:\"column:id;primaryKey\"`",
			work: "`gorm:\"column:id;autoIncrement\"`",
			want: "`gorm:\"column:id;primaryKey;autoIncrement\"`",
		},
		{
			name: "gorm same declarations keep database value",
			base: "`gorm:\"column:id;type:bigint;\"`",
			work: "`gorm:\"column:id;type:int;\"`",
			want: "`gorm:\"column:id;type:bigint;\"`",
		},
		{
			name: "empty base tag uses work tag",
			base: "",
			work: "`json:\"id\"`",
			want: "`json:\"id\"`",
		},
		{
			name: "empty work tag uses base tag",
			base: "`json:\"id\"`",
			work: "",
			want: "`json:\"id\"`",
		},
		{
			name: "same tags use base",
			base: "`json:\"id\"  gorm:\"column:id\"`",
			work: "`json:\"id\" gorm:\"column:id\"`",
			want: "`json:\"id\"  gorm:\"column:id\"`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mergeStructTags(tt.base, tt.work); got != tt.want {
				t.Fatalf("mergeStructTags() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMergePreservesFuncAndMethodComments(t *testing.T) {
	baseSrc := "package models\n\n" +
		"type User struct {\n" +
		"\tId uint64 `json:\"id\"`\n" +
		"}\n\n" +
		"func (do User) TableName() string { return \"users\" }\n\n" +
		"func (do User) GetId() uint64 { return do.Id }\n\n" +
		"func BaseFunc() {}\n"
	workSrc := "package models\n\n" +
		"type User struct {\n" +
		"\tId uint64 `json:\"id\"`\n" +
		"}\n\n" +
		"// TableName 行注释\n" +
		"func (do User) TableName() string { return \"users\" }\n\n" +
		"/*\n" +
		"GetId 块注释\n" +
		"*/\n" +
		"func (do User) GetId() uint64 { return do.Id }\n\n" +
		"// WorkMethod 方法前置注释\n" +
		"func (do User) WorkMethod() {}\n\n" +
		"/* BlockFunc 函数前置块注释 */\n" +
		"func BlockFunc() {}\n\n" +
		"// BaseFunc 行注释\n" +
		"func BaseFunc() {}\n"

	dir := t.TempDir()
	baseFile := filepath.Join(dir, "base.go")
	workFile := filepath.Join(dir, "work.go")
	if err := os.WriteFile(baseFile, []byte(baseSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(workFile, []byte(workSrc), 0644); err != nil {
		t.Fatal(err)
	}

	code, err := MergeFiles(baseFile, workFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// TableName 行注释",
		"GetId 块注释",
		"// WorkMethod 方法前置注释",
		"/* BlockFunc 函数前置块注释 */",
		"// BaseFunc 行注释",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("merged code does not contain %q:\n%s", want, code)
		}
	}
}

func TestMergePreservesStructFieldComments(t *testing.T) {
	baseSrc := "package models\n\n" +
		"type User struct {\n" +
		"\tId    uint64 `json:\"id\"`\n" +
		"\t// 基础邮箱注释\n" +
		"\tEmail string `json:\"email\"`\n" +
		"\tName  string `json:\"name\"`\n" +
		"}\n\n" +
		"type Other struct {\n" +
		"\t// 基础Id注释\n" +
		"\tId uint64 `json:\"id\"`\n" +
		"}\n"
	workSrc := "package models\n\n" +
		"type User struct {\n" +
		"\tId uint64 `json:\"id\"`\n" +
		"\t// 工作区邮箱注释\n" +
		"\tEmail string `json:\"email\"`\n" +
		"\t/*\n" +
		"\t* 工作区名称块注释\n" +
		"\t*/\n" +
		"\tName string `json:\"name\"`\n" +
		"\t// 新增年龄注释\n" +
		"\tAge int `json:\"age\"`\n" +
		"\t// 行尾注释字段\n" +
		"\t// 新增地址注释\n" +
		"\tAddress string `json:\"address\"`\n" +
		"}\n\n" +
		"type Other struct {\n" +
		"\tId uint64 `json:\"id\"`\n" +
		"}\n"

	dir := t.TempDir()
	baseFile := filepath.Join(dir, "base.go")
	workFile := filepath.Join(dir, "work.go")
	if err := os.WriteFile(baseFile, []byte(baseSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(workFile, []byte(workSrc), 0644); err != nil {
		t.Fatal(err)
	}

	code, err := MergeFiles(baseFile, workFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// 工作区邮箱注释",
		"工作区名称块注释",
		"// 新增年龄注释",
		"// 行尾注释字段",
		"// 新增地址注释",
		"// 基础Id注释",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("merged code does not contain %q:\n%s", want, code)
		}
	}
	if strings.Contains(code, "基础邮箱注释") {
		t.Fatalf("merged code should replace base field comment with work comment:\n%s", code)
	}
}

func TestMergeTypesMergesStructTags(t *testing.T) {
	baseSrc := "package models\n\ntype User struct {\n" +
		"\tId       uint64    `json:\"id\" gorm:\"column:id;primaryKey;autoIncrement;\"`\n" +
		"\tUserName string    `json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index:i_user_name;\" sqlca:\"nullable\"`\n" +
		"\tState    UserState `json:\"state\" gorm:\"column:state;type:tinyint(1);default:0;null;\" sqlca:\"nullable\"`\n" +
		"}\n"
	workSrc := "package models\n\ntype User struct {\n" +
		"\tId       uint64    `json:\"id\" gorm:\"column:id;primaryKey;autoIncrement;\"`\n" +
		"\tUserName string    `json:\"user_name\" gorm:\"column:user_name;type:varchar(32);index;\"`\n" +
		"\tState    UserState `json:\"state\" gorm:\"column:state;type:tinyint(1);default:0;null;\"`\n" +
		"}\n"

	dir := t.TempDir()
	baseFile := filepath.Join(dir, "base.go")
	workFile := filepath.Join(dir, "work.go")
	if err := os.WriteFile(baseFile, []byte(baseSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(workFile, []byte(workSrc), 0644); err != nil {
		t.Fatal(err)
	}

	code, err := MergeFiles(baseFile, workFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"gorm:\"column:user_name;type:varchar(32);index:i_user_name;\" sqlca:\"nullable\"",
		"gorm:\"column:state;type:tinyint(1);default:0;null;\" sqlca:\"nullable\"",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("merged code does not contain %q:\n%s", want, code)
		}
	}
}
