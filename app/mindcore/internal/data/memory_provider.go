package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/memoryvariable"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/go-kratos/kratos/v2/log"
)

var _ external.Memory = (*memoryProvider)(nil)

// memoryProvider implements runtime.MemoryProvider using Ent.
type memoryProvider struct {
	data *Data
	log  *log.Helper
}

func NewMemoryProvider(data *Data, logger log.Logger) *memoryProvider {
	return &memoryProvider{data: data, log: log.NewHelper(logger)}
}

func (p *memoryProvider) LoadMemory(ctx context.Context, agentID int64) (map[string]string, error) {
	// Query by BizID (agent ID as string) and BizType=1 (agent)
	vars, err := p.data.db.MemoryVariable.Query().
		Where(
			memoryvariable.BizTypeEQ(1), // 1=agent
			memoryvariable.BizIDEQ(int64ToString(agentID)),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(vars))
	for _, v := range vars {
		result[v.Keyword] = v.Content
	}
	return result, nil
}

func int64ToString(n int64) string {
	if n == 0 {
		return "0"
	}
	var negative bool
	if n < 0 {
		negative = true
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if negative {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
