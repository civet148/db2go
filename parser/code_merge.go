package parser

import (
	"errors"
	"fmt"
	"go/format"
	"os"
	"strconv"
	"strings"

	"github.com/civet148/log"
)

const (
	importPkgPrefix         = "import"
	importPkgMultiPrefix    = "import ("
	importPkgMultiSuffix    = ")"
	varDeclarePrefix        = "var"
	varDeclareMultiPrefix   = "var ("
	varDeclareMultiSuffix   = ")"
	constDeclarePrefix      = "const"
	constDeclareMultiPrefix = "const ("
	constDeclareMultiSuffix = ")"
	typeDeclarePrefix       = "type"
	importEmptyDeclare      = "import ()"
	varEmptyDeclare         = "var ()"
	constEmptyDeclare       = "import()"
)

var replaceChars = map[string]string{
	" ":  "",
	"\t": "",
	"\n": "",
	"\r": "",
}

func MergeFiles(base, work string) (code string, err error) {
	resBase, err := ParseGoFile(base)
	if err != nil {
		return "", log.Errorf("解析导出代码文件[%v]失败，错误：%v", base, err.Error())
	}
	resWork, err := ParseGoFile(work)
	if err != nil {
		return "", log.Errorf("解析工作代码文件[%v]失败，错误：%v", work, err.Error())
	}
	return MergeCode(resBase, resWork, true)
}

// MergeCode 合并两个差异代码
// base: 基础代码
// work: 工作代码
// return: merge合并后的代码内容
func MergeCode(base, work *GoFileParseResult, needFormat bool) (string, error) {
	var merge string

	if base == nil || work == nil {
		return merge, errors.New("base or work code parse result is nil")
	}
	merge += "package " + base.PackageName + "\n\n"

	var importCodes = mergeImportPackages(base, work)
	for _, code := range importCodes {
		merge = merge + code.String()
	}
	merge += "\n"

	var constCodes = mergeConsts(base, work)
	for _, code := range constCodes {
		merge = merge + code.String()
		merge += "\n"
	}

	var varCodes = mergeVars(base, work)
	for _, code := range varCodes {
		merge = merge + code.String()
	}
	merge += "\n"

	var typesCodes = mergeTypes(base, work)
	for _, code := range typesCodes {
		merge = merge + code.String()
		merge += "\n"
	}

	var funcCodes = mergeFuncs(base, work)
	for _, code := range funcCodes {
		merge = merge + code.String()
		merge += "\n"
	}
	if needFormat {
		fmtCode, err := format.Source([]byte(merge))
		if err != nil {
			return "", fmt.Errorf("格式化合并后的代码失败：%s", err.Error())
		}
		merge = string(fmtCode)
	}
	return merge, nil
}

func mergeImportPackages(base, work *GoFileParseResult) (codes []*CodeLine) {
	return mergePackageVarConst(base.Imports, work.Imports, importPkgPrefix, importPkgMultiPrefix, importPkgMultiSuffix)
}

func mergeVars(base, work *GoFileParseResult) (codes []*CodeLine) {
	return mergePackageVarConst(base.Vars, work.Vars, varDeclarePrefix, varDeclareMultiPrefix, varDeclareMultiSuffix)
}

func mergeConsts(base, work *GoFileParseResult) (codes []*CodeBlock) {
	var codeHashMap = make(map[string]*CodeBlock)
	var lineHashMap = make(map[string]*CodeLine)
	for _, cb := range base.Consts {
		key := cb.GetHash()
		codeHashMap[key] = cb
		codes = append(codes, cb)
		for _, line := range cb.Lines {
			lineHashMap[line.GetHash()] = line
		}
	}

	for _, cb := range work.Consts {
		key := cb.GetHash()
		if _, ok := codeHashMap[key]; !ok {
			for _, lc := range cb.Lines {
				var code string
				if lc.Key != "" { //单独声明
					code = strings.Replace(lc.Code, constDeclarePrefix, "", 1)
				} else {
					if strings.Contains(lc.Code, constDeclareMultiPrefix) || strings.Contains(lc.Code, constDeclareMultiSuffix) {
						continue
					}
					code = lc.Code
				}
				if _, ok = lineHashMap[CodeHash(code)]; ok {
					lc.Disabled = true
				}
			}
			if cb.IsEmpty() {
				continue
			}
			codes = append(codes, cb)
		}
	}
	return codes
}

func mergePackageVarConst(baseLineBlocks, workLineBlocks []*CodeBlock, singlePrefix, multiPrefix, multiSuffix string) (codes []*CodeLine) {
	var codeHashMap = make(map[string]*CodeLine)
	if len(baseLineBlocks) == 0 && len(workLineBlocks) == 0 {
		return nil
	}
	codes = append(codes, &CodeLine{
		Raw:  multiPrefix,
		Code: multiPrefix,
	})
	for _, lb := range baseLineBlocks {
		if lb.IsEmpty() {
			continue
		}
		for _, lc := range lb.Lines {
			var code string
			if lc.Key != "" { //单独声明
				code = strings.Replace(lc.Code, singlePrefix, "", 1)
			} else { // 多行声明
				if strings.Contains(lc.Code, multiPrefix) || strings.Contains(lc.Code, multiSuffix) {
					continue
				}
				code = lc.Code
			}
			codes = append(codes, &CodeLine{
				Raw:     code + " " + lc.Comment,
				Code:    code,
				Comment: lc.Comment,
			})
			codeHashMap[CodeHash(code)] = lc
		}
	}
	for _, lb := range workLineBlocks {
		if lb.IsEmpty() {
			continue
		}
		for _, lc := range lb.Lines {
			var code string
			if lc.Key != "" { //单独声明
				code = strings.Replace(lc.Code, singlePrefix, "", 1)
			} else {
				if strings.Contains(lc.Code, multiPrefix) || strings.Contains(lc.Code, multiSuffix) {
					continue
				}
				code = lc.Code
			}
			if _, ok := codeHashMap[CodeHash(code)]; !ok {
				codes = append(codes, &CodeLine{
					Raw:     code + " " + lc.Comment,
					Code:    code,
					Comment: lc.Comment,
				})
			}
		}
	}

	codes = append(codes, &CodeLine{
		Raw:  multiSuffix,
		Code: multiSuffix,
	})
	return codes
}

func mergeTypes(base, work *GoFileParseResult) (types []*TypeInfo) {
	var baseFields = make(map[string]*CodeLine)
	var baseMethods = make(map[string]*CodeBlock)
	for _, bt := range base.Types {
		for _, line := range bt.Lines {
			if line.GetKey() == "" || line.IsTypeStart() || line.IsTypeEnd() {
				continue
			}
			baseFields[line.Key] = line
		}
		for _, method := range bt.Methods {
			baseMethods[method.GetKey()] = method
		}
	}
	for k, wt := range work.Types {
		if _, ok := base.Types[k]; !ok {
			types = append(types, wt)
			continue
		}
		for i, line := range wt.Lines {
			if line.GetKey() == "" || line.IsTypeStart() || line.IsTypeEnd() {
				continue
			}
			leading := fieldLeadingComments(wt.Lines, i)
			var ok bool
			var bt *TypeInfo
			var bl *CodeLine
			bt, ok = base.Types[k]
			if bl, ok = baseFields[line.Key]; !ok {
				bt.InsertField(appendFieldComments(leading, line)...)
			} else {
				// 合并字段上方的声明注释
				mergeFieldLeadingComments(bt, bl, leading)
				if isEmptyComment(bl.Comment) && !isEmptyComment(line.Comment) {
					bl.Comment = line.Comment
				}
				if bl.GetIsStruct() && line.GetIsStruct() { // 合并字段tag，相同tag以数据库导出为准，工作区独有的tag保留
					bl.Tag = mergeStructTags(bl.GetTag(), line.GetTag())
				}
				if line.GetField() != "" && bl.GetType() != line.GetType() { // 数据库导出的字段类型跟当前工作区代码不一致，以工作区代码为准
					getterKey := fmt.Sprintf("Func.%s.Get%s", bt.Name, line.Field)
					setterKey := fmt.Sprintf("Func.%s.Set%s", bt.Name, line.Field)
					var getterFunc, setterFunc *CodeBlock
					getterFunc, ok = baseMethods[getterKey]
					if ok {
						for _, fl := range getterFunc.Lines {
							fl.Code = strings.Replace(fl.Code, bl.Type, line.Type, 1) // 替换原有类型
						}
					}
					setterFunc, ok = baseMethods[setterKey]
					if ok {
						for _, fl := range setterFunc.Lines {
							fl.Code = strings.Replace(fl.Code, bl.Type, line.Type, 1) // 替换原有类型
						}
					}
					bl.Type = line.GetType()
				}
			}
		}
		for _, method := range wt.Methods {
			if bm, ok := baseMethods[method.GetKey()]; ok {
				// 合并已有方法的声明注释，不改变原有方法体合并逻辑
				mergeLeadingComments(bm, method)
				continue
			}
			if bt, ok := base.Types[k]; ok {
				bt.InsertMethod(method)
			}
		}
	}
	for _, bt := range base.Types {
		types = append(types, bt)
	}
	return types
}

// structTagItem 结构体tag中的单个定义（key:"value"）
type structTagItem struct {
	key   string
	raw   string
	value string
}

// tagDeclaration 分号分隔tag值中的单个声明（如gorm中的column:user_name）
type tagDeclaration struct {
	key string
	raw string
}

// mergeStructTags 合并两个结构体字段tag。
// 相同key的tag以base(数据库导出)为准，work(工作区)中独有的tag追加到结果中。
// 对于gorm这类通过分号分隔声明的tag，再按声明项做一次合并。
func mergeStructTags(baseTag, workTag string) string {
	baseTag = strings.TrimSpace(baseTag)
	workTag = strings.TrimSpace(workTag)
	if baseTag == "" {
		return workTag
	}
	if workTag == "" {
		return baseTag
	}

	baseItems := parseStructTags(baseTag)
	workItems := parseStructTags(workTag)
	if len(baseItems) == 0 || len(workItems) == 0 {
		return baseTag
	}

	workItemMap := make(map[string]structTagItem, len(workItems))
	for _, item := range workItems {
		if _, ok := workItemMap[item.key]; !ok {
			workItemMap[item.key] = item
		}
	}

	baseKeys := make(map[string]struct{}, len(baseItems))
	merged := make([]string, 0, len(baseItems)+len(workItems))
	changed := false
	for _, item := range baseItems {
		mergedRaw := item.raw
		if workItem, ok := workItemMap[item.key]; ok {
			if value, ok := mergeTagDeclarations(item.key, item.value, workItem.value); ok {
				mergedRaw = item.key + ":" + strconv.Quote(value)
				changed = true
			}
		}
		merged = append(merged, mergedRaw)
		baseKeys[item.key] = struct{}{}
	}

	for _, item := range workItems {
		if _, ok := baseKeys[item.key]; ok {
			continue
		}
		baseKeys[item.key] = struct{}{}
		merged = append(merged, item.raw)
		changed = true
	}
	if !changed {
		return baseTag
	}
	return "`" + strings.Join(merged, " ") + "`"
}

// mergeTagDeclarations 合并分号分隔的tag声明。
// 相同声明名以base(数据库导出)为准，work(工作区)中独有的声明追加到结果中。
func mergeTagDeclarations(key, baseValue, workValue string) (string, bool) {
	// gorm tag固定按分号合并；其他tag只有在值包含分号时才按分号声明合并
	if !strings.EqualFold(key, "gorm") && !strings.Contains(baseValue, ";") && !strings.Contains(workValue, ";") {
		return "", false
	}
	baseValue = strings.TrimSpace(baseValue)
	workValue = strings.TrimSpace(workValue)
	if baseValue == "" || workValue == "" {
		return "", false
	}

	baseDecls, baseTrailing := parseTagDeclarations(baseValue)
	workDecls, _ := parseTagDeclarations(workValue)
	if len(baseDecls) == 0 || len(workDecls) == 0 {
		return "", false
	}

	baseKeys := make(map[string]struct{}, len(baseDecls))
	merged := make([]string, 0, len(baseDecls)+len(workDecls))
	for _, decl := range baseDecls {
		merged = append(merged, decl.raw)
		baseKeys[decl.key] = struct{}{}
	}

	var extra []string
	for _, decl := range workDecls {
		if _, ok := baseKeys[decl.key]; ok {
			continue
		}
		baseKeys[decl.key] = struct{}{}
		extra = append(extra, decl.raw)
	}
	if len(extra) == 0 {
		return "", false
	}
	merged = append(merged, extra...)

	value := strings.Join(merged, ";")
	if baseTrailing {
		value += ";"
	}
	return value, true
}

// parseTagDeclarations 解析分号分隔的tag值，保留声明顺序和base的结尾分号风格。
func parseTagDeclarations(value string) (decls []tagDeclaration, trailing bool) {
	parts := splitTagDeclarations(value)
	if len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		trailing = true
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key := part
		if idx := strings.IndexByte(part, ':'); idx >= 0 {
			key = part[:idx]
		}
		decls = append(decls, tagDeclaration{
			key: strings.ToUpper(strings.TrimSpace(key)),
			raw: part,
		})
	}
	return decls, trailing
}

// splitTagDeclarations 按分号拆分tag值，忽略引号内和反斜杠转义的分号。
func splitTagDeclarations(value string) []string {
	var parts []string
	start := 0
	var quote byte
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case ';':
			parts = append(parts, value[start:i])
			start = i + 1
		}
	}
	parts = append(parts, value[start:])
	return parts
}

// parseStructTags 解析结构体tag为key和原始定义，保留原始顺序。
func parseStructTags(tag string) []structTagItem {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return nil
	}
	if tag[0] == '"' { // 双引号字符串形式的tag
		if unquoted, err := strconv.Unquote(tag); err == nil {
			tag = unquoted
		}
	} else {
		tag = strings.TrimPrefix(tag, "`")
		tag = strings.TrimSuffix(tag, "`")
	}

	var items []structTagItem
	for i := 0; i < len(tag); {
		for i < len(tag) && isTagSpace(tag[i]) {
			i++
		}
		if i >= len(tag) {
			break
		}
		start := i
		for i < len(tag) && tag[i] != ':' && !isTagSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] != ':' { // 非法定义，按原样保留
			for i < len(tag) && !isTagSpace(tag[i]) {
				i++
			}
			items = append(items, structTagItem{key: tag[start:i], raw: tag[start:i]})
			continue
		}
		key := tag[start:i]
		i++ // 跳过冒号
		valueStart := i
		if i < len(tag) && tag[i] == '"' {
			i++
			for i < len(tag) {
				if tag[i] == '\\' {
					i += 2
					continue
				}
				if tag[i] == '"' {
					i++
					break
				}
				i++
			}
		} else {
			for i < len(tag) && !isTagSpace(tag[i]) {
				i++
			}
		}
		if key != "" {
			value := tag[valueStart:i]
			if strings.HasPrefix(value, "\"") {
				if unquoted, err := strconv.Unquote(value); err == nil {
					value = unquoted
				}
			}
			items = append(items, structTagItem{key: key, raw: tag[start:i], value: value})
		}
	}
	return items
}

func isTagSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func mergeFuncs(base, work *GoFileParseResult) []*CodeBlock {
	var codeFuncMap = make(map[string]*CodeBlock)
	for _, bf := range base.Functions {
		codeFuncMap[bf.GetKey()] = bf
	}
	for _, wf := range work.Functions {
		if bf, ok := codeFuncMap[wf.GetKey()]; ok {
			// 合并已有函数的声明注释，不改变原有函数合并逻辑
			mergeLeadingComments(bf, wf)
			continue
		}
		base.Functions = insertBeforeLast(base.Functions, wf)
	}
	return base.Functions
}

// leadingComments 获取代码块中声明行之前的文档注释行
func leadingComments(cb *CodeBlock) []*CodeLine {
	if cb == nil {
		return nil
	}
	declIdx := -1
	for i, line := range cb.Lines {
		if line == nil {
			continue
		}
		if line.Key != "" {
			declIdx = i
			break
		}
	}
	if declIdx <= 0 {
		return nil
	}
	return cb.Lines[:declIdx]
}

// mergeLeadingComments 用工作区代码块的声明注释替换或补充基础代码块的声明注释
func mergeLeadingComments(base, work *CodeBlock) {
	if base == nil || work == nil {
		return
	}
	comments := leadingComments(work)
	if len(comments) == 0 {
		return
	}
	baseComments := leadingComments(base)
	merged := make([]*CodeLine, 0, len(comments)+len(base.Lines)-len(baseComments))
	for _, line := range comments {
		if line == nil {
			continue
		}
		copied := *line
		copied.Key = ""
		merged = append(merged, &copied)
	}
	merged = append(merged, base.Lines[len(baseComments):]...)
	base.Lines = merged
}

// fieldLeadingComments 获取结构体字段上方紧邻的注释行（支持行注释和多行块注释）
func fieldLeadingComments(lines []*CodeLine, fieldIdx int) []*CodeLine {
	if fieldIdx <= 0 || fieldIdx > len(lines) {
		return nil
	}
	start := fieldIdx
	for start > 0 {
		line := lines[start-1]
		if line == nil || line.Key != "" || line.IsTypeStart() || line.IsTypeEnd() {
			break
		}
		// 空行不属于字段注释
		if strings.TrimSpace(line.Code) == "" && strings.TrimSpace(line.Comment) == "" {
			break
		}
		start--
	}
	return lines[start:fieldIdx]
}

// copyCommentLines 复制注释行，避免注释行被当作字段声明输出
func copyCommentLines(lines []*CodeLine) []*CodeLine {
	if len(lines) == 0 {
		return nil
	}
	copied := make([]*CodeLine, 0, len(lines))
	for _, line := range lines {
		if line == nil {
			continue
		}
		c := *line
		c.Key = ""
		c.IsStruct = false
		copied = append(copied, &c)
	}
	return copied
}

// appendFieldComments 返回字段前置注释行与字段行的组合
func appendFieldComments(comments []*CodeLine, field *CodeLine) []*CodeLine {
	return append(copyCommentLines(comments), field)
}

// mergeFieldLeadingComments 用工作区字段上方的注释替换基础字段上方的注释
func mergeFieldLeadingComments(bt *TypeInfo, field *CodeLine, comments []*CodeLine) {
	if bt == nil || field == nil || len(comments) == 0 {
		return
	}
	fieldIdx := -1
	for i, line := range bt.Lines {
		if line == field {
			fieldIdx = i
			break
		}
	}
	if fieldIdx < 0 {
		return
	}
	existing := fieldLeadingComments(bt.Lines, fieldIdx)
	start := fieldIdx - len(existing)
	merged := make([]*CodeLine, 0, len(bt.Lines)-len(existing)+len(comments))
	merged = append(merged, bt.Lines[:start]...)
	merged = append(merged, copyCommentLines(comments)...)
	merged = append(merged, bt.Lines[fieldIdx:]...)
	bt.Lines = merged
}

func SaveFileWithFormat(code, output string) (err error) {
	data, err := format.Source([]byte(code))
	if err != nil {
		return err
	}
	return os.WriteFile(output, data, 0644)
}

func isEmptyComment(comment string) bool {
	comment = strings.TrimSpace(comment)
	comment = strings.Replace(comment, "\n", "", -1)
	comment = strings.ReplaceAll(comment, "\r", "")
	comment = strings.ReplaceAll(comment, "\t", "")
	return comment == "" || comment == "//" || comment == "/**/"
}
