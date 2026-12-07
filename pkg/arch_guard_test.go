package pkg_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const modulePrefix = "github.com/aqcool/cool-platform/"

// TestBackendLayerBoundaries 自动守卫后端分层依赖边界：
// 1. internal/server 严禁依赖 internal/data
// 2. internal/service 严禁依赖 internal/data 或 ent
// 3. internal/biz 严禁直连 go-redis，且严禁依赖 ent 谓词子包
// 4. internal/data 严禁反向依赖 internal/service 或本服务 api/gen/<service>/
func TestBackendLayerBoundaries(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	appDir := filepath.Join(repoRoot, "app")
	fset := token.NewFileSet()

	err = filepath.WalkDir(appDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == "ent" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		if len(parts) < 4 || parts[0] != "app" || parts[2] != "internal" {
			return nil
		}
		svc := parts[1]
		layer := parts[3]

		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			return nil
		}

		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			switch layer {
			case "server":
				if strings.HasPrefix(importPath, modulePrefix+"app/"+svc+"/internal/data") {
					t.Errorf("layer violation: server file %s must not import data (%s)", rel, importPath)
				}
				if strings.HasPrefix(importPath, "github.com/redis/go-redis") {
					t.Errorf("layer violation: server file %s must not import go-redis directly (%s)", rel, importPath)
				}
			case "service":
				if strings.HasPrefix(importPath, modulePrefix+"app/"+svc+"/internal/data") {
					t.Errorf("layer violation: service file %s must not import data/ent (%s)", rel, importPath)
				}
				if strings.HasPrefix(importPath, "github.com/redis/go-redis") {
					t.Errorf("layer violation: service file %s must not import go-redis directly (%s)", rel, importPath)
				}
			case "infra":
				if strings.HasPrefix(importPath, modulePrefix+"app/"+svc+"/internal/service") {
					t.Errorf("layer violation: infra file %s must not import service (%s)", rel, importPath)
				}
			case "biz":
				if strings.HasPrefix(importPath, "github.com/redis/go-redis") {
					t.Errorf("layer violation: biz file %s must not import go-redis directly (%s)", rel, importPath)
				}
				entPrefix := modulePrefix + "app/" + svc + "/internal/data/ent/"
				if strings.HasPrefix(importPath, entPrefix) {
					t.Errorf("layer violation: biz file %s must not import ent subpackage (%s)", rel, importPath)
				}
				dataRoot := modulePrefix + "app/" + svc + "/internal/data"
				if importPath == dataRoot {
					t.Errorf("layer violation: biz file %s must not import data package (%s)", rel, importPath)
				}
			case "data":
				if strings.HasPrefix(importPath, modulePrefix+"app/"+svc+"/internal/service") {
					t.Errorf("layer violation: data file %s must not import service (%s)", rel, importPath)
				}
				ownAPIPrefix := modulePrefix + "api/gen/" + svc + "/"
				if strings.HasPrefix(importPath, ownAPIPrefix) {
					t.Errorf("layer violation: data file %s must not import own service api/gen (%s)", rel, importPath)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk app dir: %v", err)
	}
}

// TestPkgSharedAcrossServices 守卫 pkg/ 仅放跨服务公用基础包（被 >=2 个服务直接或经 pkg 间接使用）。
func TestPkgSharedAcrossServices(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	pkgEntries, err := filepath.Glob(filepath.Join(repoRoot, "pkg", "*"))
	if err != nil {
		t.Fatalf("glob pkg: %v", err)
	}
	topPkgDirs := make([]string, 0, len(pkgEntries))
	for _, entry := range pkgEntries {
		info, statErr := filepath.Glob(filepath.Join(entry, "*.go"))
		subInfo, _ := filepath.Glob(filepath.Join(entry, "*", "*.go"))
		if (statErr == nil && len(info) > 0) || len(subInfo) > 0 {
			topPkgDirs = append(topPkgDirs, filepath.Base(entry))
		}
	}

	// 记录每个顶层 pkg 目录被哪些 app/<svc> 直接使用，以及被哪些其他 pkg/<other> 间接依赖。
	directServices := make(map[string]map[string]struct{}, len(topPkgDirs))
	pkgDependedBy := make(map[string]map[string]struct{}, len(topPkgDirs))
	for _, p := range topPkgDirs {
		directServices[p] = make(map[string]struct{})
		pkgDependedBy[p] = make(map[string]struct{})
	}

	fset := token.NewFileSet()
	scanRoot := func(dir string, onImport func(rel, imp string)) {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return walkErr
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return nil
			}
			for _, imp := range file.Imports {
				onImport(rel, strings.Trim(imp.Path.Value, `"`))
			}
			return nil
		})
	}

	scanRoot(filepath.Join(repoRoot, "app"), func(rel, imp string) {
		if !strings.HasPrefix(imp, modulePrefix+"pkg/") {
			return
		}
		svc := strings.Split(rel, "/")[1]
		topPkg := strings.Split(strings.TrimPrefix(imp, modulePrefix+"pkg/"), "/")[0]
		if _, ok := directServices[topPkg]; ok {
			directServices[topPkg][svc] = struct{}{}
		}
	})

	scanRoot(filepath.Join(repoRoot, "pkg"), func(rel, imp string) {
		if !strings.HasPrefix(imp, modulePrefix+"pkg/") {
			return
		}
		srcParts := strings.Split(rel, "/")
		if len(srcParts) < 2 {
			return
		}
		srcPkg := srcParts[1]
		dstPkg := strings.Split(strings.TrimPrefix(imp, modulePrefix+"pkg/"), "/")[0]
		if srcPkg != dstPkg {
			if _, ok := pkgDependedBy[dstPkg]; ok {
				pkgDependedBy[dstPkg][srcPkg] = struct{}{}
			}
		}
	})

	// 传递闭包：若 pkg/A 被 pkg/B 依赖，则使用 pkg/B 的服务也间接使用 pkg/A。
	effectiveServices := func(topPkg string) []string {
		visited := map[string]bool{topPkg: true}
		queue := []string{topPkg}
		svcs := make(map[string]struct{})
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for svc := range directServices[cur] {
				svcs[svc] = struct{}{}
			}
			for parent := range pkgDependedBy[cur] {
				if !visited[parent] {
					visited[parent] = true
					queue = append(queue, parent)
				}
			}
		}
		out := make([]string, 0, len(svcs))
		for svc := range svcs {
			out = append(out, svc)
		}
		slices.Sort(out)
		return out
	}

	// message 作为跨租户通知与验证码投递基础设施保留在 pkg/，当前主要由 polaris 直接实例化并在后续开放给其他服务复用。
	sharedCapabilityPkgs := map[string]bool{
		"message": true,
	}

	for _, topPkg := range topPkgDirs {
		svcs := effectiveServices(topPkg)
		if len(svcs) < 2 && !sharedCapabilityPkgs[topPkg] {
			t.Errorf("pkg/%s is only used by %d service(s) (%v); move single-service code into app/<svc>/internal/infra/", topPkg, len(svcs), svcs)
		}
	}
}

// TestNoLegacyAuthOrPlaintextIdentity 守卫认证边界：
// 1. 禁止回退使用旧 pkg/auth 或 MapClaims
// 2. 禁止在网关/中间件清洗边界之外解析或读取明文 X-User-* 头
func TestNoLegacyAuthOrPlaintextIdentity(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fset := token.NewFileSet()
	for _, rootDir := range []string{"app", "pkg"} {
		absDir := filepath.Join(repoRoot, rootDir)
		err := filepath.WalkDir(absDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if d.Name() == "ent" || d.Name() == "vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Errorf("parse %s: %v", rel, err)
				return nil
			}
			for _, imp := range file.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				if impPath == modulePrefix+"pkg/auth" || strings.HasPrefix(impPath, modulePrefix+"pkg/auth/") {
					t.Errorf("auth boundary violation: %s imports legacy %s (use pkg/authn or pkg/authz)", rel, impPath)
				}
			}
			allowPlaintextHeader := strings.HasPrefix(rel, "app/gateway/middleware/authn/") ||
				strings.HasPrefix(rel, "pkg/middleware/") ||
				strings.HasPrefix(rel, "pkg/authn/")
			ast.Inspect(file, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.Ident:
					if node.Name == "MapClaims" {
						t.Errorf("auth boundary violation: %s uses MapClaims (use typed authn.Claims)", rel)
					}
				case *ast.BasicLit:
					if !allowPlaintextHeader && node.Kind == token.STRING {
						if strings.Contains(strings.ToLower(node.Value), "x-user-") {
							t.Errorf("auth boundary violation: %s references plaintext header %s outside gateway/pkg/middleware", rel, node.Value)
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", rootDir, err)
		}
	}
}

// TestTenantGuardCoversAllTenantSchemas 守卫 Core 与 MindCore 中所有含 tenant_id 的 ENT 实体均已在 tenant_guard.go 注册拦截。
func TestTenantGuardCoversAllTenantSchemas(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	schemaStructRe := regexp.MustCompile(`type\s+(\w+)\s+struct\s*\{\s*ent\.Schema`)

	// Permission / PermissionGroup 通过 PermissionCatalog 查询 tenant_id IN (0, current)，刻意不由全局拦截器注入单一 tenant_id。
	allowedOmissions := map[string]map[string]bool{
		"polaris": {
			"Permission":      true,
			"PermissionGroup": true,
		},
		"mindcore": {},
	}

	for _, svc := range []string{"polaris", "mindcore"} {
		schemaDir := filepath.Join(repoRoot, "app", svc, "internal", "data", "ent", "schema")
		guardPath := filepath.Join(repoRoot, "app", svc, "internal", "data", "tenant_guard.go")
		guardBytes, err := os.ReadFile(guardPath)
		if err != nil {
			t.Fatalf("read %s: %v", guardPath, err)
		}
		guardSrc := string(guardBytes)

		entries, err := os.ReadDir(schemaDir)
		if err != nil {
			t.Fatalf("read schema dir %s: %v", schemaDir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(schemaDir, entry.Name()))
			if err != nil {
				t.Fatalf("read schema %s: %v", entry.Name(), err)
			}
			src := string(raw)
			if !strings.Contains(src, `"tenant_id"`) && !strings.Contains(src, "TenantMixin") {
				continue
			}
			matches := schemaStructRe.FindAllStringSubmatch(src, -1)
			for _, m := range matches {
				entity := m[1]
				if allowedOmissions[svc][entity] {
					continue
				}
				queryType := "*ent." + entity + "Query"
				if !strings.Contains(guardSrc, queryType) {
					t.Errorf("tenant guard gap in %s: schema %s (%s) has tenant_id but is missing %s in tenant_guard.go",
						svc, entity, entry.Name(), queryType)
				}
				if svc == "polaris" {
					typeConst := "ent.Type" + entity
					if !strings.Contains(guardSrc, typeConst) {
						t.Errorf("tenant guard gap in %s: schema %s (%s) is missing %s in tenantScopedEntities",
							svc, entity, entry.Name(), typeConst)
					}
				}
			}
		}
	}
}

// TestServiceAuthzPoliciesFailClosed 守卫 Core 与 MindCore 的默认入口策略保持 Fail-Closed（Authorized + TenantRequired）。
func TestServiceAuthzPoliciesFailClosed(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fset := token.NewFileSet()
	for _, svc := range []string{"polaris", "mindcore"} {
		rel := filepath.Join("app", svc, "internal", "service", "authz_policy.go")
		file, err := parser.ParseFile(fset, filepath.Join(repoRoot, rel), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		foundFallback := false
		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok || key.Name != "Fallback" {
				return true
			}
			foundFallback = true
			lit, ok := kv.Value.(*ast.CompositeLit)
			if !ok {
				t.Errorf("%s: Fallback must be an authz.EndpointPolicy literal", rel)
				return false
			}
			var accessVal, tenantVal string
			for _, elt := range lit.Elts {
				fieldKV, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				fieldKey, ok := fieldKV.Key.(*ast.Ident)
				if !ok {
					continue
				}
				sel, ok := fieldKV.Value.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				switch fieldKey.Name {
				case "Access":
					accessVal = sel.Sel.Name
				case "Tenant":
					tenantVal = sel.Sel.Name
				}
			}
			if accessVal != "Authorized" {
				t.Errorf("%s: Fallback.Access must be Authorized (Fail-Closed), got %q", rel, accessVal)
			}
			if tenantVal != "TenantRequired" {
				t.Errorf("%s: Fallback.Tenant must be TenantRequired, got %q", rel, tenantVal)
			}
			return false
		})
		if !foundFallback {
			t.Errorf("%s: missing Fallback policy configuration", rel)
		}
	}
}

// TestAuditEventsNeverExposeSecrets 守卫管理审计事件（RecordAdminEvent）的 Representation 不包含明文密钥或口令字段。
func TestAuditEventsNeverExposeSecrets(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	forbiddenKeys := map[string]bool{
		"secret":        true,
		"client_secret": true,
		"password":      true,
		"password_hash": true,
		"private_key":   true,
		"access_token":  true,
		"refresh_token": true,
		"id_token":      true,
	}
	fset := token.NewFileSet()
	appDir := filepath.Join(repoRoot, "app")
	err = filepath.WalkDir(appDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == "ent" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fnIdent, ok := call.Fun.(*ast.Ident)
			if !ok || fnIdent.Name != "RecordAdminEvent" || len(call.Args) < 2 {
				return true
			}
			lit, ok := call.Args[1].(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				fieldKey, ok := kv.Key.(*ast.Ident)
				if !ok || fieldKey.Name != "Representation" {
					continue
				}
				repLit, ok := kv.Value.(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, repElt := range repLit.Elts {
					repKV, ok := repElt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					bl, ok := repKV.Key.(*ast.BasicLit)
					if !ok || bl.Kind != token.STRING {
						continue
					}
					keyName := strings.ToLower(strings.Trim(bl.Value, `"`))
					if forbiddenKeys[keyName] {
						t.Errorf("audit secret leak in %s: RecordAdminEvent.Representation must not include sensitive key %q", rel, keyName)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk app dir: %v", err)
	}
}

// TestMarkdownRelativeLinksValid 守卫仓库保留的规则与说明文档中不存在失效的相对路径链接。
func TestMarkdownRelativeLinksValid(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	mdLinkRe := regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)
	checkFile := func(rel string) {
		abs := filepath.Join(repoRoot, filepath.FromSlash(rel))
		raw, err := os.ReadFile(abs)
		if err != nil {
			if os.IsNotExist(err) {
				return
			}
			t.Errorf("read %s: %v", rel, err)
			return
		}
		for _, m := range mdLinkRe.FindAllStringSubmatch(string(raw), -1) {
			href := strings.TrimSpace(m[1])
			if href == "" || strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") ||
				strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "file://") {
				continue
			}
			hrefPath := strings.SplitN(strings.SplitN(href, "#", 2)[0], "?", 2)[0]
			if hrefPath == "" {
				continue
			}
			if strings.HasPrefix(hrefPath, "~") {
				t.Errorf("broken home-relative markdown link in %s: %s", rel, href)
				continue
			}
			target := filepath.Clean(filepath.Join(filepath.Dir(abs), filepath.FromSlash(hrefPath)))
			if _, statErr := os.Stat(target); statErr != nil {
				t.Errorf("broken relative markdown link in %s -> %s (%v)", rel, href, statErr)
			}
		}
	}

	checkFile("AGENTS.md")
	for _, rootDir := range []string{".agents", "docs"} {
		absDir := filepath.Join(repoRoot, rootDir)
		if _, err := os.Stat(absDir); os.IsNotExist(err) {
			continue
		}
		_ = filepath.WalkDir(absDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if d.Name() == "license" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".md") {
				return nil
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			// 保留用户未提交编辑的 auth.md；其余保留文档均必须保证相对链接有效。
			if rel == "docs/module/core/api/auth.md" {
				return nil
			}
			checkFile(rel)
			return nil
		})
	}
}
