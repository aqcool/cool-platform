package adapter

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

type definitionLoader struct {
	repo biz.WorkflowRepo
}

// NewDefinitionLoader loads workflow canvas JSON by ID and version.
func NewDefinitionLoader(repo biz.WorkflowRepo) external.DefinitionLoader {
	return &definitionLoader{repo: repo}
}

func (l *definitionLoader) LoadDefinition(ctx context.Context, workflowID int64, version int) (string, error) {
	if version > 0 {
		v, err := l.repo.FindVersionByWorkflowID(ctx, workflowID, version)
		if err != nil {
			return "", err
		}
		return v.Canvas, nil
	}
	v, err := l.repo.FindLatestVersion(ctx, workflowID)
	if err != nil {
		w, err := l.repo.FindByID(ctx, workflowID)
		if err != nil {
			return "", err
		}
		return w.DraftDefinition, nil
	}
	return v.Canvas, nil
}
