package integration

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type IntegrationUsageQuery struct {
	TenantID      int64
	IntegrationID int64
	CapabilityID  int64
	StartAt       time.Time
	EndAt         time.Time
}

// IntegrationUsageRecord is written exactly once for each upstream attempt.
// Adapters should prefer provider-reported usage and explicitly mark estimates.
type IntegrationUsageRecord struct {
	TenantID          int64
	IntegrationID     int64
	CapabilityID      int64
	SourceType        string
	SourceID          int64
	UserID            int64
	RequestID         string
	Attempt           int
	ProviderRequestID string
	TraceID           string
	SpanID            string
	Status            string
	UsageSource       string
	DurationMS        int64
	InputTokens       int64
	OutputTokens      int64
	CachedInputTokens int64
	ReasoningTokens   int64
	TotalTokens       int64
	ImageCount        int64
	VideoCount        int64
	AudioDurationMS   int64
	CharacterCount    int64
	DocumentPageCount int64
	CostMicros        int64
	Currency          string
	ErrorCode         string
	Metadata          map[string]any
}

func (uc *IntegrationUsecase) RecordIntegrationUsage(ctx context.Context, record IntegrationUsageRecord) error {
	if record.TenantID <= 0 {
		if claims, ok := authn.FromContext(ctx); ok {
			record.TenantID = claims.TenantID
			if record.UserID <= 0 {
				record.UserID = claims.UserID
			}
		}
	}
	if record.TenantID <= 0 || record.IntegrationID <= 0 || record.CapabilityID <= 0 {
		return errors.BadRequest("INTEGRATION_USAGE", "tenant_id、integration_id 和 capability_id 不能为空")
	}
	if strings.TrimSpace(record.RequestID) == "" {
		record.RequestID = uuid.NewString()
	}
	if record.Attempt < 1 {
		record.Attempt = 1
	}
	if record.Status == "" {
		record.Status = UsageStatusSucceeded
	}
	if record.UsageSource == "" {
		record.UsageSource = UsageSourceUnavailable
	}
	if record.TotalTokens == 0 {
		record.TotalTokens = record.InputTokens + record.OutputTokens
	}
	if record.SourceType == "" {
		record.SourceType = "api"
	}
	if record.CostMicros <= 0 {
		capability, err := uc.repo.FindCapabilityByID(ctx, record.CapabilityID)
		if err != nil {
			return err
		}
		if capability.IntegrationID != record.IntegrationID {
			return errors.BadRequest("INTEGRATION_USAGE", "能力不属于该集成")
		}
		record.CostMicros, record.Currency = calculateUsageCost(capability.BillingRates, record)
	}
	usage := &ent.IntegrationUsage{
		TenantID:          record.TenantID,
		IntegrationID:     record.IntegrationID,
		CapabilityID:      record.CapabilityID,
		SourceType:        record.SourceType,
		SourceID:          record.SourceID,
		UserID:            record.UserID,
		RequestID:         record.RequestID,
		Attempt:           record.Attempt,
		ProviderRequestID: record.ProviderRequestID,
		TraceID:           record.TraceID,
		SpanID:            record.SpanID,
		DurationMs:        record.DurationMS,
		InputTokens:       record.InputTokens,
		OutputTokens:      record.OutputTokens,
		CachedInputTokens: record.CachedInputTokens,
		ReasoningTokens:   record.ReasoningTokens,
		TotalTokens:       record.TotalTokens,
		ImageCount:        record.ImageCount,
		VideoCount:        record.VideoCount,
		AudioDurationMs:   record.AudioDurationMS,
		CharacterCount:    record.CharacterCount,
		DocumentPageCount: record.DocumentPageCount,
		CostMicros:        record.CostMicros,
		Currency:          strings.ToUpper(strings.TrimSpace(record.Currency)),
		ErrorCode:         record.ErrorCode,
		Metadata:          record.Metadata,
	}
	if !setUsageStatus(usage, record.Status) {
		return errors.BadRequest("INTEGRATION_USAGE", "无效的使用记录状态")
	}
	if !setUsageSource(usage, record.UsageSource) {
		return errors.BadRequest("INTEGRATION_USAGE", "无效的使用记录来源")
	}
	return uc.repo.CreateIntegrationUsage(ctx, usage)
}

func setUsageStatus(usage *ent.IntegrationUsage, status string) bool {
	switch status {
	case UsageStatusSucceeded:
		usage.Status = UsageStatusSucceeded
	case UsageStatusFailed:
		usage.Status = UsageStatusFailed
	default:
		return false
	}
	return true
}

func setUsageSource(usage *ent.IntegrationUsage, source string) bool {
	switch source {
	case UsageSourceProvider:
		usage.UsageSource = UsageSourceProvider
	case UsageSourceEstimated:
		usage.UsageSource = UsageSourceEstimated
	case UsageSourceUnavailable:
		usage.UsageSource = UsageSourceUnavailable
	default:
		return false
	}
	return true
}

// calculateUsageCost applies the frozen billing declaration on the capability.
// A missing price intentionally returns zero: the usage fact remains valid, but
// the system must not invent a monetary amount for an unknown provider tariff.
func calculateUsageCost(rates []map[string]interface{}, record IntegrationUsageRecord) (int64, string) {
	var total float64
	currency := ""
	for _, rate := range billingRatesFromJSON(rates) {
		if rate.Price == nil || rate.GetUnitQuantity() <= 0 || (rate.GetCurrency() != "" && rate.GetCurrency() != "CNY") {
			continue
		}
		var quantity int64
		switch rate.GetMetric() {
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_REQUEST:
			quantity = 1
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_INPUT_TOKENS:
			quantity = record.InputTokens
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS:
			quantity = record.OutputTokens
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_IMAGE:
			quantity = record.ImageCount
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_VIDEO:
			quantity = record.VideoCount
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS:
			quantity = record.AudioDurationMS
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_CHARACTER:
			quantity = record.CharacterCount
		case v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE:
			quantity = record.DocumentPageCount
		}
		if quantity <= 0 {
			continue
		}
		total += float64(quantity) / float64(rate.GetUnitQuantity()) * rate.GetPrice() * 1_000_000
		if currency == "" {
			currency = rate.GetCurrency()
		}
	}
	if total <= 0 {
		return 0, currency
	}
	return int64(math.Round(total)), currency
}

func (uc *IntegrationUsecase) GetIntegrationUsageSummary(ctx context.Context, req *v1.GetIntegrationUsageSummaryRequest) (*v1.GetIntegrationUsageSummaryResponse, error) {
	tenantID, _, err := integrationIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uc.repo.FindByID(ctx, req.GetIntegrationId()); err != nil {
		return nil, err
	}
	query, _, err := usageQuery(tenantID, req.GetIntegrationId(), req.GetCapabilityId(), req.GetStartAt(), req.GetEndAt(), req.GetTimezone())
	if err != nil {
		return nil, err
	}
	rows, err := uc.repo.ListIntegrationUsage(ctx, query)
	if err != nil {
		return nil, err
	}
	capabilities, err := uc.repo.ListCapabilities(ctx, req.GetIntegrationId())
	if err != nil {
		return nil, err
	}
	byCapability := map[int64]*usageAccumulator{}
	total := &usageAccumulator{}
	for _, row := range rows {
		current := byCapability[row.CapabilityID]
		if current == nil {
			current = &usageAccumulator{}
			byCapability[row.CapabilityID] = current
		}
		current.add(row)
		total.add(row)
	}
	items := make([]*v1.CapabilityUsageSummary, 0, len(capabilities))
	for _, capability := range capabilities {
		if req.CapabilityId != nil && capability.ID != req.GetCapabilityId() {
			continue
		}
		acc := byCapability[capability.ID]
		if acc == nil {
			acc = &usageAccumulator{}
		}
		items = append(items, &v1.CapabilityUsageSummary{
			CapabilityId:   capability.ID,
			CapabilityName: capability.Name,
			CapabilityType: capability.CapabilityType,
			Category:       capabilityCategoryToProto(string(capability.Category)),
			Metrics:        acc.proto(),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CapabilityName < items[j].CapabilityName })
	return &v1.GetIntegrationUsageSummaryResponse{Total: total.proto(), Capabilities: items}, nil
}

func (uc *IntegrationUsecase) GetIntegrationUsageTrend(ctx context.Context, req *v1.GetIntegrationUsageTrendRequest) (*v1.GetIntegrationUsageTrendResponse, error) {
	tenantID, _, err := integrationIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uc.repo.FindByID(ctx, req.GetIntegrationId()); err != nil {
		return nil, err
	}
	query, location, err := usageQuery(tenantID, req.GetIntegrationId(), req.GetCapabilityId(), req.GetStartAt(), req.GetEndAt(), req.GetTimezone())
	if err != nil {
		return nil, err
	}
	rows, err := uc.repo.ListIntegrationUsage(ctx, query)
	if err != nil {
		return nil, err
	}
	granularity := req.GetGranularity()
	if granularity == v1.UsageGranularity_USAGE_GRANULARITY_UNSPECIFIED {
		granularity = v1.UsageGranularity_USAGE_GRANULARITY_DAY
	}
	buckets := map[time.Time]*usageAccumulator{}
	for _, row := range rows {
		bucket := usageBucket(row.CreatedAt, location, granularity)
		acc := buckets[bucket]
		if acc == nil {
			acc = &usageAccumulator{}
			buckets[bucket] = acc
		}
		acc.add(row)
	}
	starts := make([]time.Time, 0, len(buckets))
	for start := range buckets {
		starts = append(starts, start)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].Before(starts[j]) })
	items := make([]*v1.UsageTrendPoint, 0, len(starts))
	for _, start := range starts {
		items = append(items, &v1.UsageTrendPoint{BucketStart: timestamppb.New(start), Metrics: buckets[start].proto()})
	}
	return &v1.GetIntegrationUsageTrendResponse{Items: items}, nil
}

const maxIntegrationUsageRange = 90 * 24 * time.Hour

func usageQuery(tenantID, integrationID, capabilityID int64, start, end *timestamppb.Timestamp, timezone string) (IntegrationUsageQuery, *time.Location, error) {
	if start == nil || end == nil || !start.IsValid() || !end.IsValid() {
		return IntegrationUsageQuery{}, nil, errors.BadRequest("USAGE_RANGE", "start_at 和 end_at 必须有效")
	}
	startAt, endAt := start.AsTime(), end.AsTime()
	if !endAt.After(startAt) || endAt.Sub(startAt) > maxIntegrationUsageRange {
		return IntegrationUsageQuery{}, nil, errors.BadRequest("USAGE_RANGE", "使用时间范围必须为正且不超过 90 天")
	}
	location := time.UTC
	if strings.TrimSpace(timezone) != "" {
		var err error
		location, err = time.LoadLocation(timezone)
		if err != nil {
			return IntegrationUsageQuery{}, nil, errors.BadRequest("USAGE_TIMEZONE", "时区无效")
		}
	}
	return IntegrationUsageQuery{TenantID: tenantID, IntegrationID: integrationID, CapabilityID: capabilityID, StartAt: startAt, EndAt: endAt}, location, nil
}

func usageBucket(value time.Time, location *time.Location, granularity v1.UsageGranularity) time.Time {
	local := value.In(location)
	if granularity == v1.UsageGranularity_USAGE_GRANULARITY_HOUR {
		return time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), 0, 0, 0, location).UTC()
	}
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location).UTC()
}

type usageAccumulator struct {
	requests, successes, failures                            int64
	input, output, cached, reasoning, tokens                 int64
	images, videos, audio, characters, pages, duration, cost int64
	currency                                                 string
}

func (a *usageAccumulator) add(row *ent.IntegrationUsage) {
	a.requests++
	switch string(row.Status) {
	case UsageStatusSucceeded:
		a.successes++
	case UsageStatusFailed:
		a.failures++
	}
	a.input += row.InputTokens
	a.output += row.OutputTokens
	a.cached += row.CachedInputTokens
	a.reasoning += row.ReasoningTokens
	if row.TotalTokens > 0 {
		a.tokens += row.TotalTokens
	} else {
		a.tokens += row.InputTokens + row.OutputTokens
	}
	a.images += row.ImageCount
	a.videos += row.VideoCount
	a.audio += row.AudioDurationMs
	a.characters += row.CharacterCount
	a.pages += row.DocumentPageCount
	a.duration += row.DurationMs
	a.cost += row.CostMicros
	if row.Currency != "" {
		if a.currency == "" {
			a.currency = row.Currency
		} else if a.currency != row.Currency {
			a.currency = ""
		}
	}
}

func (a *usageAccumulator) proto() *v1.UsageMetrics {
	average := int64(0)
	if a.requests > 0 {
		average = a.duration / a.requests
	}
	return &v1.UsageMetrics{
		RequestCount:      a.requests,
		SuccessCount:      a.successes,
		FailureCount:      a.failures,
		InputTokens:       a.input,
		OutputTokens:      a.output,
		CachedTokens:      a.cached,
		ReasoningTokens:   a.reasoning,
		TotalTokens:       a.tokens,
		ImageCount:        a.images,
		VideoCount:        a.videos,
		AudioDurationMs:   a.audio,
		CharacterCount:    a.characters,
		DocumentPageCount: a.pages,
		TotalDurationMs:   a.duration,
		AverageDurationMs: average,
		TotalCostMicros:   a.cost,
		Currency:          a.currency,
	}
}
