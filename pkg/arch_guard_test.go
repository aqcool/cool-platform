package pkg_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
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
			case "service":
				if strings.HasPrefix(importPath, modulePrefix+"app/"+svc+"/internal/data") {
					t.Errorf("layer violation: service file %s must not import data/ent (%s)", rel, importPath)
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

	// message 作为跨租户通知与验证码投递基础设施保留在 pkg/，当前主要由 core 直接实例化并在后续开放给其他服务复用。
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
