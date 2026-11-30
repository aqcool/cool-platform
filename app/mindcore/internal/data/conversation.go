package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/conversation"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/message"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type conversationRepo struct {
	data *Data
}

type messageRepo struct {
	data *Data
}

// NewConversationRepo creates a new ConversationRepo instance.
func NewConversationRepo(data *Data) *conversationRepo {
	return &conversationRepo{data: data}
}

// NewMessageRepo creates a new MessageRepo instance.
func NewMessageRepo(data *Data) *messageRepo {
	return &messageRepo{data: data}
}

// ConversationRepo implementation

func (r *conversationRepo) FindByID(ctx context.Context, id int64) (*ent.Conversation, error) {
	var po *ent.Conversation
	var err error
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		po, err = r.data.db.Conversation.Query().
			Where(conversation.IDEQ(id), conversation.TenantIDEQ(tenantID)).
			Only(ctx)
	} else {
		po, err = r.data.db.Conversation.Get(ctx, id)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrConversationNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *conversationRepo) ListConversations(ctx context.Context, opts ...biz.ListOption) ([]*ent.Conversation, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Conversation{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, conversation.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Conversation.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *conversationRepo) CountConversations(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Conversation{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, conversation.TenantIDEQ(tenantID))
	}
	return r.data.db.Conversation.Query().Where(conditions...).Count(ctx)
}

func (r *conversationRepo) CreateConversation(ctx context.Context, c *ent.Conversation) (*ent.Conversation, error) {
	builder := r.data.db.Conversation.Create().
		SetID(idgen.NextId()).
		SetUserID(c.UserID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if c.AppID != 0 {
		builder.SetAppID(c.AppID)
	}
	if c.AgentID != 0 {
		builder.SetAgentID(c.AgentID)
	}
	if c.WorkflowID != 0 {
		builder.SetWorkflowID(c.WorkflowID)
	}
	if c.Title != "" {
		builder.SetTitle(c.Title)
	}
	if c.ContextJSON != "" {
		builder.SetContextJSON(c.ContextJSON)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *conversationRepo) UpdateConversation(ctx context.Context, c *ent.Conversation) (*ent.Conversation, error) {
	builder := r.data.db.Conversation.UpdateOneID(c.ID)
	if c.Title != "" {
		builder.SetTitle(c.Title)
	}
	if c.ContextJSON != "" {
		builder.SetContextJSON(c.ContextJSON)
	}
	if c.Status > 0 {
		builder.SetStatus(c.Status)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *conversationRepo) DeleteConversation(ctx context.Context, id int64) error {
	return r.data.db.Conversation.UpdateOneID(id).SetStatus(3).Exec(ctx) // 3=已删除
}

// MessageRepo implementation

func (r *messageRepo) ListMessages(ctx context.Context, conversationID int64, opts ...biz.ListOption) ([]*ent.Message, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Message{
		message.ConversationIDEQ(conversationID),
		ents.ApplyFilter(o.Filter),
		message.DeletedAtIsNil(),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, message.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Message.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *messageRepo) CountMessages(ctx context.Context, conversationID int64, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Message{
		message.ConversationIDEQ(conversationID),
		ents.ApplyFilter(opts.Filter),
		message.DeletedAtIsNil(),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, message.TenantIDEQ(tenantID))
	}
	return r.data.db.Message.Query().Where(conditions...).Count(ctx)
}

func (r *messageRepo) CreateMessage(ctx context.Context, m *ent.Message) (*ent.Message, error) {
	builder := r.data.db.Message.Create().
		SetID(idgen.NextId()).
		SetConversationID(m.ConversationID).
		SetRole(m.Role).
		SetContentType(m.ContentType)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if m.Content != "" {
		builder.SetContent(m.Content)
	}
	if m.ToolCallJSON != "" {
		builder.SetToolCallJSON(m.ToolCallJSON)
	}
	if m.TokenUsageJSON != "" {
		builder.SetTokenUsageJSON(m.TokenUsageJSON)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *messageRepo) DeleteByConversationID(ctx context.Context, conversationID int64) error {
	preds := []predicate.Message{message.ConversationIDEQ(conversationID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		preds = append(preds, message.TenantIDEQ(tenantID))
	}
	now := time.Now()
	err := r.data.db.Message.Update().
		Where(preds...).
		SetNillableDeletedAt(&now).
		Exec(ctx)
	return err
}
