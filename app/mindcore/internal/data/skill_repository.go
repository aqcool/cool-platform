package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"gopkg.in/yaml.v3"
	"trpc.group/trpc-go/trpc-agent-go/skill"
)

type scopedSkillRepository struct {
	sharedRoots []string
	tenantRoots []string
	userRoots   []string
	dbRepo      biz.SkillRepo
	log         *slog.Logger
}

func newSkillsRepositoryFromEnv(logger *slog.Logger, dbRepos ...biz.SkillRepo) skill.Repository {
	sharedRoots := skillRootListFromEnv("MINDCORE_SHARED_SKILLS_ROOT")
	sharedRoots = append(sharedRoots, skillRootListFromEnv("MINDCORE_SKILLS_ROOTS")...)
	sharedRoots = append(sharedRoots, skillRootListFromEnv("MINDCORE_SKILLS_ROOT")...)
	sharedRoots = append(sharedRoots, skillRootListFromEnv(skill.EnvSkillsRoot)...)
	tenantRoots := skillRootListFromEnv("MINDCORE_TENANT_SKILLS_ROOT")
	userRoots := skillRootListFromEnv("MINDCORE_USER_SKILLS_ROOT")
	var dbRepo biz.SkillRepo
	if len(dbRepos) > 0 {
		dbRepo = dbRepos[0]
	}
	if len(sharedRoots) == 0 && len(tenantRoots) == 0 && len(userRoots) == 0 && dbRepo == nil {
		return nil
	}
	return &scopedSkillRepository{
		sharedRoots: dedupeStrings(sharedRoots),
		tenantRoots: dedupeStrings(tenantRoots),
		userRoots:   dedupeStrings(userRoots),
		dbRepo:      dbRepo,
		log:         logger,
	}
}

func (r *scopedSkillRepository) Summaries() []skill.Summary {
	return skill.SummariesForContext(context.Background(), r)
}

func (r *scopedSkillRepository) Get(name string) (*skill.Skill, error) {
	return skill.GetForContext(context.Background(), r, name)
}

func (r *scopedSkillRepository) Path(name string) (string, error) {
	return skill.PathForContext(context.Background(), r, name)
}

func (r *scopedSkillRepository) Roots() []string {
	return r.rootsForContext(context.Background())
}

func (r *scopedSkillRepository) SummariesForContext(ctx context.Context) []skill.Summary {
	var out []skill.Summary
	if r.dbRepo != nil {
		items, err := r.dbRepo.ListActiveSkills(ctx)
		if err != nil {
			r.warn(ctx, "mindcore database skills unavailable", err)
		} else {
			for _, item := range items {
				out = append(out, skill.Summary{Name: item.Name, Description: item.Description})
			}
		}
	}
	if repo, err := r.repositoryForContext(ctx); err == nil {
		out = append(out, repo.Summaries()...)
	}
	return dedupeSkillSummaries(out)
}

func (r *scopedSkillRepository) GetForContext(ctx context.Context, name string) (*skill.Skill, error) {
	if r.dbRepo != nil {
		if item, err := r.dbRepo.FindSkillByName(ctx, name); err == nil {
			return databaseSkill(item)
		}
	}
	repo, err := r.repositoryForContext(ctx)
	if err != nil {
		return nil, err
	}
	return repo.Get(name)
}

func (r *scopedSkillRepository) PathForContext(ctx context.Context, name string) (string, error) {
	if r.dbRepo != nil {
		if item, err := r.dbRepo.FindSkillByName(ctx, name); err == nil {
			return databaseSkillPath(item)
		}
	}
	repo, err := r.repositoryForContext(ctx)
	if err != nil {
		return "", err
	}
	return repo.Path(name)
}

func databaseSkill(item *ent.Skill) (*skill.Skill, error) {
	if item == nil {
		return nil, fmt.Errorf("database skill is nil")
	}
	files, err := biz.ParseSkillFilesJSON(item.DocsJSON)
	if err != nil {
		return nil, err
	}
	out := &skill.Skill{Summary: skill.Summary{Name: item.Name, Description: item.Description}, Body: item.Content}
	for _, file := range files {
		if isSkillContextFile(file.Path) {
			out.Docs = append(out.Docs, skill.Doc{Path: file.Path, Content: file.Content})
		}
	}
	return out, nil
}

func databaseSkillPath(item *ent.Skill) (string, error) {
	files, err := biz.ParseSkillFilesJSON(item.DocsJSON)
	if err != nil {
		return "", err
	}
	frontMatter, err := yaml.Marshal(struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}{Name: item.Name, Description: item.Description})
	if err != nil {
		return "", fmt.Errorf("encode skill front matter: %w", err)
	}
	dir, err := os.MkdirTemp("", "mindcore-skill-")
	if err != nil {
		return "", err
	}
	content := fmt.Sprintf("---\n%s---\n\n%s\n", frontMatter, item.Content)
	if err := os.WriteFile(filepath.Join(dir, skill.SkillFile), []byte(content), 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	for _, file := range files {
		path := filepath.Join(dir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			_ = os.RemoveAll(dir)
			return "", err
		}
		if err := os.WriteFile(path, []byte(file.Content), 0o600); err != nil {
			_ = os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

func isSkillContextFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".md" || ext == ".txt"
}

func dedupeSkillSummaries(items []skill.Summary) []skill.Summary {
	out := make([]skill.Summary, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if _, ok := seen[item.Name]; ok {
			continue
		}
		seen[item.Name] = struct{}{}
		out = append(out, item)
	}
	return out
}

func (r *scopedSkillRepository) repositoryForContext(ctx context.Context) (skill.Repository, error) {
	roots := r.rootsForContext(ctx)
	if len(roots) == 0 {
		return nil, fmt.Errorf("skill repository: no roots configured")
	}
	return skill.NewFSRepository(roots...)
}

func (r *scopedSkillRepository) rootsForContext(ctx context.Context) []string {
	roots := append([]string(nil), r.sharedRoots...)
	claims, _ := authn.FromContext(ctx)
	tenantID := claims.TenantID
	userID := claims.UserID
	if tenantID > 0 {
		for _, root := range r.tenantRoots {
			roots = append(roots, expandSkillRoot(root, tenantID, userID))
		}
	}
	if tenantID > 0 && userID > 0 {
		for _, root := range r.userRoots {
			roots = append(roots, expandSkillRoot(root, tenantID, userID))
		}
	}
	return dedupeStrings(roots)
}

func (r *scopedSkillRepository) warn(ctx context.Context, msg string, err error) {
	if r != nil && r.log != nil {
		r.log.WarnContext(ctx, msg, "error", err)
	}
}

func skillRootListFromEnv(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	return splitList(raw)
}

func splitList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\t'
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func expandSkillRoot(root string, tenantID, userID int64) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return ""
	}
	repl := strings.NewReplacer(
		"{tenant_id}", fmt.Sprintf("%d", tenantID),
		"{tenant}", fmt.Sprintf("%d", tenantID),
		"{user_id}", fmt.Sprintf("%d", userID),
		"{user}", fmt.Sprintf("%d", userID),
	)
	return filepath.Clean(repl.Replace(root))
}

func dedupeStrings(items []string) []string {
	out := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
