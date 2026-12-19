package schema

import (
	"fmt"
	"go/format"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/civet148/db2go/parser"
	"github.com/civet148/log"
)

type FieldStyle int

const (
	FieldStyle_Default    FieldStyle = iota // 默认跟数据库字段一致
	FieldStyle_SmallCamel                   // 小驼峰
	FieldStyle_BigCamel                     // 大驼峰
)

func writeToFile(strOutputPath, strBody string, direct bool) (err error) {
	// 文件不存在，以创建并覆盖方式生成新的文件
	if direct || !isFileExist(strOutputPath) {
		var newCode []byte
		if newCode, err = format.Source([]byte(strBody)); err != nil {
			return log.Errorf("格式化新导出代码文件内容失败，请检查db2go导出逻辑! 错误：%v", err.Error())
		}
		if err = writeFileContext(strOutputPath, string(newCode)); err != nil {
			return log.Errorf("生成文件[%v]失败：%v", strOutputPath, err.Error())
		}
		log.Infof("写入代码文件[%v]成功", strOutputPath)
	} else {
		var oldCode []byte
		oldCode, err = ioutil.ReadFile(strOutputPath)
		if err != nil {
			return log.Errorf("读取代码文件[%v]失败：%v", strOutputPath, err.Error())
		}
		if _, err = format.Source(oldCode); err != nil {
			return log.Errorf("格式化旧代码文件[%v]失败，请检查代码再重试! 错误：%v", strOutputPath, err.Error())
		}

		var tempDir string
		tempDir, err = os.MkdirTemp("", "db2go")
		if err != nil {
			return log.Errorf("创建临时目录失败：%v", err.Error())
		}
		defer func() {
			if err != nil {
				_ = os.RemoveAll(tempDir)
			}
		}()

		tempFilePath := filepath.Join(tempDir, extractFileName(strOutputPath))
		var newCode []byte
		if newCode, err = format.Source([]byte(strBody)); err != nil {
			return log.Errorf("格式化新导出代码文件内容失败，请检查db2go导出逻辑! 错误：%v", err.Error())
		}
		if err = writeFileContext(tempFilePath, string(newCode)); err != nil {
			return log.Errorf("生成临时代码文件[%v]失败，错误：%v", tempFilePath, err.Error())
		}
		var mergeCode string
		mergeCode, err = parser.MergeFiles(tempFilePath, strOutputPath)
		if err != nil {
			return log.Errorf("合并代码文件[%v]和[%v]失败，%v", tempFilePath, strOutputPath, err.Error())
		}
		if err = writeToFile(strOutputPath, mergeCode, true); err != nil {
			return log.Errorf("写入代码文件[%v]失败，%v", strOutputPath, err.Error())
		}
	}
	return nil
}

func writeFileContext(output, content string) (err error) {
	file, err := os.OpenFile(output, os.O_CREATE|os.O_RDWR|os.O_TRUNC, os.ModePerm)
	if err != nil {
		return err
	}
	_, err = file.WriteString(content)
	if err != nil {
		return err
	}
	return nil
}

func extractFileName(path string) string {
	return filepath.Base(path)
}

// command 执行一个命令并处理其输出和错误
// 参数:
//
//	name: 要执行的命令名称
//	args: 命令的参数（可变参数）
//
// 返回值:
//
//	err: 执行命令过程中可能发生的错误
func command(debug bool, name string, args ...string) (err error) {
	// 用于存储命令及其参数的字符串切片
	var prints []string
	// 将命令名称添加到切片中
	prints = append(prints, name)
	// 将所有参数添加到切片中
	prints = append(prints, args...)
	// 将命令及其参数用空格连接成一个完整的命令字符串
	msg := strings.Join(prints, " ")
	if debug {
		log.Infof("[%v]", msg)
	}
	out, err := exec.Command(name, args...).CombinedOutput()
	// 执行命令并获取输出和错误
	var strOutput = string(out)
	// 将输出转换为字符串
	if err != nil {
		// 如果执行过程中发生错误
		log.Printf(strOutput)
		// 打印错误输出
		return err
		// 返回错误
	}
	if len(strOutput) > 0 {
		// 如果有输出内容且不为空
		fmt.Println(strOutput)
		// 打印命令输出
	}
	return nil
	// 执行成功，返回nil
}

func isFileExist(strFilePath string) bool {
	_, err := os.Stat(strFilePath)
	return err == nil
}

func FieldStyleFromString(s string) FieldStyle {
	switch strings.ToLower(s) {
	case "small_camel", "smallcamel", "small", "s":
		return FieldStyle_SmallCamel
	case "big_camel", "bigcamel", "big", "b":
		return FieldStyle_BigCamel
	}
	return FieldStyle_Default
}

// ConvertFieldStyle 数据库字段名风格转换
func ConvertFieldStyle(strColName string, style FieldStyle) string {
	if style == FieldStyle_Default || strColName == "" {
		return strColName
	}

	// 分割单词（支持蛇形命名法和连字符命名法）
	var words []string
	wordStart := 0

	for i, ch := range strColName {
		if ch == '_' || ch == '-' {
			if i > wordStart {
				words = append(words, strColName[wordStart:i])
			}
			wordStart = i + 1
		} else if i == len(strColName)-1 {
			words = append(words, strColName[wordStart:])
		}
	}

	// 如果没有分隔符，直接返回原字符串
	if len(words) == 0 {
		return strColName
	}

	// 根据风格转换
	var result string
	switch style {
	case FieldStyle_SmallCamel:
		// 小驼峰：第一个单词全小写，后续单词首字母大写
		for i, word := range words {
			if i == 0 {
				result += strings.ToLower(word)
			} else {
				result += capitalizeFirst(word)
			}
		}

	case FieldStyle_BigCamel:
		// 大驼峰：所有单词首字母大写
		for _, word := range words {
			result += capitalizeFirst(word)
		}
	}

	return result
}

// capitalizeFirst 将单词首字母大写，其他字母小写
func capitalizeFirst(word string) string {
	if word == "" {
		return word
	}

	// 处理全大写的情况（如ID、URL等缩写）
	if isAllUpper(word) {
		return word
	}

	// 首字母大写，其他字母小写
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}

// isAllUpper 检查字符串是否全大写
func isAllUpper(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.IsUpper(r) {
			return false
		}
	}
	return s != ""
}

func BigCamelCase(strIn string) (strOut string) {
	var idxUnderLine = int(-1)
	for i, v := range strIn {
		strChr := string(v)
		if i == 0 {
			strOut += strings.ToUpper(strChr)
		} else {
			if v == '_' || v == '-' {
				idxUnderLine = i //ignore
			} else {
				if i == idxUnderLine+1 {
					strOut += strings.ToUpper(strChr)
				} else {
					strOut += strChr
				}
			}
		}
	}
	return strOut
}

func SmallCamelCase(strIn string) (strOut string) {
	var idxUnderLine = int(-1)
	for i, v := range strIn {
		strChr := string(v)
		if i == 0 {
			strOut += strings.ToLower(strChr)
		} else {
			if v == '_' || v == '-' {
				idxUnderLine = i //ignore
			} else {
				if i == idxUnderLine+1 {
					strOut += strings.ToUpper(strChr)
				} else {
					strOut += strChr
				}
			}
		}
	}
	return
}

func Split(s string) (ss []string) {
	if strings.Contains(s, ",") {
		ss = strings.Split(s, ",")
	} else {
		ss = strings.Split(s, ";")
	}
	return ss
}

func TrimSpaceSlice(s []string) (ts []string) {
	for _, v := range s {
		ts = append(ts, strings.TrimSpace(v))
	}
	return
}

func GetDatabaseName(strPath string) (strName string) {
	idx := strings.LastIndex(strPath, "/")
	if idx == -1 {
		return
	}
	return strPath[idx+1:]
}

func MakeDir(strDir string) (err error) {
	if !isFileExist(strDir) {
		err = os.MkdirAll(strDir, os.ModePerm)
		if err != nil {
			return log.Errorf("make directory error: %v", err.Error())
		}
		log.Info("make directory [%v] successful", strDir)
	}
	return nil
}

func QuotePostgresIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func QuotePostgresLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func handleColumnComment(comment string) string {
	comment = strings.ReplaceAll(comment, "\r", "")  //回车
	comment = strings.ReplaceAll(comment, "\n", "")  //换行
	comment = strings.ReplaceAll(comment, ":", "：")  //英文冒号替换成中文冒号
	comment = strings.ReplaceAll(comment, ";", "；")  //英文分号替换成中文分号
	comment = strings.ReplaceAll(comment, "\"", "‘") //英文双引号替换中文单引号
	comment = strings.ReplaceAll(comment, "'", "")   //英文单引号替换中文单引号
	return comment
}

// NormalizeGormDefaultValue 规范化 gorm default 标签值
// 主要处理 PostgreSQL pg_get_expr 返回的带类型转换的默认值，例如：
//
//	'0'::integer              -> 0
//	'active'::character varying -> active
//	nextval('users_id_seq'::regclass) -> "" (自增由 autoIncrement 表示)
//	NULL::character varying   -> ""
//
// MySQL 的默认值（如 0、0.000、CURRENT_TIMESTAMP）保持原样。
func NormalizeGormDefaultValue(strDefault string) string {
	s := strings.TrimSpace(strDefault)
	if s == "" {
		return ""
	}
	s = ReplaceCRLF(s)
	if s == "" {
		return ""
	}

	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "nextval(") {
		return ""
	}

	// PostgreSQL 字符串字面量默认值，可能带有类型转换: 'value'::type
	if strings.HasPrefix(s, "'") {
		var b strings.Builder
		i := 1
		closed := false
		for i < len(s) {
			if s[i] == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					b.WriteByte('\'')
					i += 2
					continue
				}
				closed = true
				i++
				break
			}
			b.WriteByte(s[i])
			i++
		}
		if closed {
			rest := strings.TrimSpace(s[i:])
			if rest == "" || strings.HasPrefix(rest, "::") {
				return sanitizeGormDefaultValue(b.String())
			}
		}
	}

	// 未识别的 PostgreSQL 类型转换表达式不写入 gorm 标签，避免生成非法默认值
	if strings.Contains(s, "::") {
		return ""
	}

	// 去掉简单外层括号，如 (0)
	if len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if !strings.ContainsAny(inner, "()") {
			s = inner
		}
	}

	if strings.EqualFold(s, "NULL") {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(s), "nextval(") {
		return ""
	}
	return sanitizeGormDefaultValue(s)
}

func sanitizeGormDefaultValue(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || strings.EqualFold(v, "NULL") {
		return ""
	}
	// 这些字符会破坏 Go struct tag 或 gorm tag 的分隔语义
	if strings.ContainsAny(v, ";`\"\\") {
		return ""
	}
	return v
}

// 特殊复数→单数映射（覆盖所有不规则/特殊情况）
var pluralToSingular = map[string]string{
	"boxes":      "box",
	"bases":      "base",
	"cases":      "case",
	"children":   "child",
	"feet":       "foot",
	"geese":      "goose",
	"teeth":      "tooth",
	"mice":       "mouse",
	"men":        "man",
	"women":      "woman",
	"people":     "person",
	"knives":     "knife",
	"lives":      "life",
	"wives":      "wife",
	"leaves":     "leaf",
	"loaves":     "loaf",
	"potatoes":   "potato",
	"tomatoes":   "tomato",
	"phenomena":  "phenomenon",
	"profiles":   "profile",
	"data":       "data",
	"datas":      "data",
	"media":      "media",
	"quizzes":    "quiz",
	"analyses":   "analysis",
	"cities":     "city",
	"categories": "category",
	"classes":    "class",
	"buses":      "bus",
	"roles":      "role",
	"phases":     "phase",
	"houses":     "house",
	"radius":     "radius",
}

// 不可数/单复数同形单词
var uncountableWords = map[string]bool{
	"news": true,
	"is":   true,
	"as":   true,
}

// 驼峰转下划线正则
var camelRegex = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// TableNameToStructName 表名转结构体名（终极极简版）
func TableNameToStructName(tableName string) string {
	if tableName == "" {
		return ""
	}

	// 步骤1：移除前缀
	lowerName := strings.ToLower(tableName)
	cleaned := tableName
	switch {
	case strings.HasPrefix(lowerName, "tbl_"):
		cleaned = tableName[4:]
	case strings.HasPrefix(lowerName, "tb_"):
		cleaned = tableName[3:]
	case strings.HasPrefix(lowerName, "t_"):
		cleaned = tableName[2:]
	}

	// 步骤2：标准化（驼峰转下划线+小写）
	standardized := camelRegex.ReplaceAllString(cleaned, `${1}_${2}`)
	words := strings.Split(strings.ToLower(standardized), "_")
	// 过滤空单词
	filtered := make([]string, 0, len(words))
	for _, w := range words {
		if w != "" {
			filtered = append(filtered, w)
		}
	}
	if len(filtered) == 0 {
		return ""
	}

	// 步骤3：处理最后一个单词的复数（核心修复：直接用字符串函数，不用rune）
	lastWord := filtered[len(filtered)-1]
	// 优先特殊映射
	if singular, ok := pluralToSingular[lastWord]; ok {
		filtered[len(filtered)-1] = singular
	} else if !uncountableWords[lastWord] {
		// 极简复数规则：只处理最常见场景，避免截取错误
		switch {
		case strings.HasSuffix(lastWord, "ies"):
			filtered[len(filtered)-1] = strings.TrimSuffix(lastWord, "ies") + "y"
		case strings.HasSuffix(lastWord, "es"):
			filtered[len(filtered)-1] = strings.TrimSuffix(lastWord, "es")
		case strings.HasSuffix(lastWord, "s"):
			filtered[len(filtered)-1] = strings.TrimSuffix(lastWord, "s")
		}
	}

	// 步骤4：转大驼峰
	var result strings.Builder
	for _, w := range filtered {
		result.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return result.String()
}
