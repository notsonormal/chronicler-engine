package guardrails

import (
	"fmt"
	"go/ast"
	"reflect"
	"strconv"
)

// CheckStructTags rejects `db:` and `sql:` struct tags in `internal/domain/**` and
// `internal/application/**`, keeping stored row tags strictly inside storage adapters.
func CheckStructTags(path string, source []byte) ([]string, error) {
	dir := dirOf(path)
	if !isSubpkg(dir, "internal/domain") && !isSubpkg(dir, "internal/application") {
		return nil, nil
	}
	fset, file, err := parseSource(path, source)
	if err != nil {
		return nil, err
	}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		st, ok := n.(*ast.StructType)
		if !ok || st.Fields == nil {
			return true
		}
		for _, field := range st.Fields.List {
			if field.Tag == nil {
				continue
			}
			rawTag, err := strconv.Unquote(field.Tag.Value)
			if err != nil {
				continue
			}
			tag := reflect.StructTag(rawTag)
			if _, ok := tag.Lookup("db"); ok {
				out = append(out, fmt.Sprintf("%s: forbidden db struct tag in domain or application", fset.Position(field.Tag.Pos())))
			}
			if _, ok := tag.Lookup("sql"); ok {
				out = append(out, fmt.Sprintf("%s: forbidden sql struct tag in domain or application", fset.Position(field.Tag.Pos())))
			}
		}
		return true
	})
	return out, nil
}
