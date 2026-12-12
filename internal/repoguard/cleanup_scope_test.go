package repoguard

// A2（tellurion-docs:docs/reviews/2026-12-10/backend-test-validity-audit-remediation-plan.md）：
// 测试里不许无范围清表。
//
// 本仓的库侧用例以只读为主（`pgstore_test.go` 明示「用例不 TRUNCATE：与 httpapi
// 包的真库 E2E 并行跑时不能互相清表」），因此当前豁免表为空；本守卫拦的是未来
// 新写的 `DELETE FROM x` / `TRUNCATE` / `DROP TABLE` / `DISABLE TRIGGER`。
// core 侧同名腿在 tellurion/internal/repoguard/test_db_cleanup_scope_test.go。
//
// 判据（AST 只看**字符串字面量**，注释与标识符不算）：
//   - `DELETE FROM` 而同一字面量里没有 `WHERE` → 红；
//   - `TRUNCATE` / `DROP TABLE` / `DISABLE TRIGGER` → 红。
//
// 注：本仓 `internal/analysis/g2_schema_write_guard_test.go` 与 `batch_event_diff_test.go`
// 里的正则字面量写的是 `delete\s+from`（反斜杠转义，不含真正的空白），不会误命中。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type cleanupExemption struct {
	delete         bool
	truncate       bool
	dropTable      bool
	disableTrigger bool
	reason         string
}

var unscopedCleanupExemptions = map[string]cleanupExemption{
	"internal/analysis/batch_event_diff_test.go": {
		truncate: true,
		reason: "只读 SQL 判别器的正则字面量（`\\b(create|alter|drop|truncate)\\s+...`），" +
			"这里出现 truncate 一词正是为了证明写语句会被识别，语句从不执行。",
	},
	"internal/analysis/g2_schema_write_guard_test.go": {
		truncate: true,
		reason: "schema 写闸门的正则字面量（`INSERT\\s+INTO|UPDATE|DELETE\\s+FROM|TRUNCATE|...`），" +
			"是判别器本身，语句从不执行。",
	},
}

var (
	reDeleteFrom     = regexp.MustCompile(`(?is)\bdelete\s+from\b`)
	reWhere          = regexp.MustCompile(`(?is)\bwhere\b`)
	reTruncate       = regexp.MustCompile(`(?i)\btruncate\b`)
	reDropTable      = regexp.MustCompile(`(?is)\bdrop\s+table\b`)
	reDisableTrigger = regexp.MustCompile(`(?is)\bdisable\s+trigger\b`)
)

func TestTestFilesDoNotWipeTablesWithoutScope(t *testing.T) {
	t.Parallel()

	root := cleanupRepoRoot(t)
	fset := token.NewFileSet()

	var (
		scanned   int
		offenders []string
	)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "repoguard":
				return fs.SkipDir
			}
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		scanned++
		ex := unscopedCleanupExemptions[rel]

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, unqErr := strconv.Unquote(lit.Value)
			if unqErr != nil {
				return true
			}
			line := fset.Position(lit.Pos()).Line
			add := func(kind string) {
				offenders = append(offenders, rel+":"+strconv.Itoa(line)+"  "+kind)
			}

			if reDeleteFrom.MatchString(s) && !reWhere.MatchString(s) && !ex.delete {
				add("无 WHERE 的 DELETE FROM")
			}
			if reTruncate.MatchString(s) && !ex.truncate {
				add("TRUNCATE")
			}
			if reDropTable.MatchString(s) && !ex.dropTable {
				add("DROP TABLE")
			}
			if reDisableTrigger.MatchString(s) && !ex.disableTrigger {
				add("DISABLE TRIGGER")
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历测试文件失败: %v", err)
	}

	if len(offenders) > 0 {
		t.Fatalf("这些测试里出现了无范围清表（A2：清场只能删本测试创建的数据）：\n%s",
			strings.Join(offenders, "\n"))
	}

	if scanned < 10 {
		t.Fatalf("只扫到 %d 个测试文件（期望 >= 10）—— 扫描根可能走偏，本护栏的「零 offender」不可信", scanned)
	}
	t.Logf("无范围清表守卫：扫描 %d 个测试文件", scanned)
}

// cleanupRepoRoot 返回仓根：本文件在 <root>/internal/repoguard/ 下。
func cleanupRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller 失败，无法定位仓根")
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", ".."))
	if err != nil {
		t.Fatalf("解析仓根失败: %v", err)
	}
	return root
}
