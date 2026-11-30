package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowcheckpoint"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	infraworkflow "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/yitter/idgenerator-go/idgen"
	trpcgraph "trpc.group/trpc-go/trpc-agent-go/graph"
)

const checkpointWriteMergeAttempts = 8

// workflowCheckpointSaver is the PostgreSQL/MySQL-compatible persistent
// implementation of trpc-agent-go's graph.CheckpointSaver. Ent owns the table
// lifecycle; the saver stores one complete CheckpointTuple per row so PutFull
// is a single atomic row mutation.
type workflowCheckpointSaver struct {
	db       *ent.Client
	tenantID func(context.Context) int64
}

var _ trpcgraph.CheckpointSaver = (*workflowCheckpointSaver)(nil)

func newWorkflowCheckpointSaver(db *ent.Client, tenantID func(context.Context) int64) *workflowCheckpointSaver {
	if tenantID == nil {
		tenantID = func(context.Context) int64 { return 0 }
	}
	return &workflowCheckpointSaver{db: db, tenantID: tenantID}
}

func (s *workflowCheckpointSaver) Get(ctx context.Context, config map[string]any) (*trpcgraph.Checkpoint, error) {
	tuple, err := s.GetTuple(ctx, config)
	if err != nil || tuple == nil {
		return nil, err
	}
	return tuple.Checkpoint, nil
}

func (s *workflowCheckpointSaver) GetTuple(ctx context.Context, config map[string]any) (*trpcgraph.CheckpointTuple, error) {
	row, err := s.queryOne(ctx, config)
	if err != nil || row == nil {
		return nil, err
	}
	return s.rowToTuple(ctx, row)
}

func (s *workflowCheckpointSaver) List(
	ctx context.Context,
	config map[string]any,
	filter *trpcgraph.CheckpointFilter,
) ([]*trpcgraph.CheckpointTuple, error) {
	lineageID := trpcgraph.GetLineageID(config)
	if lineageID == "" {
		return nil, errors.New("lineage_id is required")
	}
	tenantID := s.tenantID(ctx)
	query := s.db.WorkflowCheckpoint.Query().Where(
		workflowcheckpoint.TenantIDEQ(tenantID),
		workflowcheckpoint.LineageIDEQ(lineageID),
	)
	if namespace := trpcgraph.GetNamespace(config); namespace != "" {
		query.Where(workflowcheckpoint.CheckpointNamespaceEQ(namespace))
	}
	if filter != nil && filter.Before != nil {
		before, err := s.queryOne(ctx, filter.Before)
		if err != nil {
			return nil, err
		}
		if before != nil {
			query.Where(workflowcheckpoint.CheckpointTsLT(before.CheckpointTs))
		}
	}
	rows, err := query.Order(
		workflowcheckpoint.ByCheckpointTs(sql.OrderDesc()),
		workflowcheckpoint.ByID(sql.OrderDesc()),
	).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workflow checkpoints: %w", err)
	}

	limit := 0
	if filter != nil {
		limit = filter.Limit
	}
	tuples := make([]*trpcgraph.CheckpointTuple, 0, len(rows))
	for _, row := range rows {
		tuple, tupleErr := s.rowToTuple(ctx, row)
		if tupleErr != nil {
			return nil, tupleErr
		}
		if !checkpointMetadataMatches(tuple.Metadata, filter) {
			continue
		}
		tuples = append(tuples, tuple)
		if limit > 0 && len(tuples) >= limit {
			break
		}
	}
	return tuples, nil
}

func (s *workflowCheckpointSaver) Put(
	ctx context.Context,
	req trpcgraph.PutRequest,
) (map[string]any, error) {
	return s.store(ctx, req.Config, req.Checkpoint, req.Metadata, nil)
}

func (s *workflowCheckpointSaver) PutFull(
	ctx context.Context,
	req trpcgraph.PutFullRequest,
) (map[string]any, error) {
	writes := append([]trpcgraph.PendingWrite(nil), req.PendingWrites...)
	return s.store(ctx, req.Config, req.Checkpoint, req.Metadata, &writes)
}

func (s *workflowCheckpointSaver) PutWrites(ctx context.Context, req trpcgraph.PutWritesRequest) error {
	lineageID := trpcgraph.GetLineageID(req.Config)
	checkpointID := trpcgraph.GetCheckpointID(req.Config)
	if lineageID == "" || checkpointID == "" {
		return errors.New("lineage_id and checkpoint_id are required")
	}
	if len(req.Writes) == 0 {
		return nil
	}

	for attempt := 0; attempt < checkpointWriteMergeAttempts; attempt++ {
		row, err := s.queryOne(ctx, req.Config)
		if err != nil {
			return err
		}
		if row == nil {
			return fmt.Errorf("checkpoint %q not found", checkpointID)
		}
		var current []trpcgraph.PendingWrite
		if len(row.PendingWrites) > 0 {
			if err := json.Unmarshal(row.PendingWrites, &current); err != nil {
				return fmt.Errorf("decode pending writes: %w", err)
			}
		}
		merged := mergeCheckpointWrites(current, req.Writes, req.TaskID)
		encoded, err := json.Marshal(merged)
		if err != nil {
			return fmt.Errorf("encode pending writes: %w", err)
		}
		affected, err := s.db.WorkflowCheckpoint.Update().
			Where(
				workflowcheckpoint.IDEQ(row.ID),
				workflowcheckpoint.RevisionEQ(row.Revision),
			).
			SetPendingWrites(encoded).
			AddRevision(1).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("merge checkpoint writes: %w", err)
		}
		if affected == 1 {
			return nil
		}
	}
	return errors.New("checkpoint writes changed concurrently; retry budget exhausted")
}

func (s *workflowCheckpointSaver) DeleteLineage(ctx context.Context, lineageID string) error {
	if lineageID == "" {
		return errors.New("lineage_id is required")
	}
	_, err := s.db.WorkflowCheckpoint.Delete().Where(
		workflowcheckpoint.TenantIDEQ(s.tenantID(ctx)),
		workflowcheckpoint.LineageIDEQ(lineageID),
	).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete workflow checkpoint lineage: %w", err)
	}
	return nil
}

// Close does not own the Ent client; its lifecycle remains with Data.
func (s *workflowCheckpointSaver) Close() error { return nil }

func (s *workflowCheckpointSaver) store(
	ctx context.Context,
	config map[string]any,
	checkpoint *trpcgraph.Checkpoint,
	metadata *trpcgraph.CheckpointMetadata,
	writes *[]trpcgraph.PendingWrite,
) (map[string]any, error) {
	if checkpoint == nil {
		return nil, errors.New("checkpoint cannot be nil")
	}
	lineageID := trpcgraph.GetLineageID(config)
	if lineageID == "" {
		return nil, errors.New("lineage_id is required")
	}
	if checkpoint.ID == "" {
		return nil, errors.New("checkpoint id is required")
	}
	if metadata == nil {
		metadata = trpcgraph.NewCheckpointMetadata(trpcgraph.CheckpointSourceUpdate, 0)
	}
	checkpointJSON, err := json.Marshal(checkpoint)
	if err != nil {
		return nil, fmt.Errorf("encode checkpoint: %w", err)
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("encode checkpoint metadata: %w", err)
	}
	namespace := trpcgraph.GetNamespace(config)
	tenantID := s.tenantID(ctx)
	timestamp := checkpoint.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now().UTC()
	}
	meta, _ := infraworkflow.RunMetadataFromContext(ctx)

	query := s.db.WorkflowCheckpoint.Query().Where(
		workflowcheckpoint.TenantIDEQ(tenantID),
		workflowcheckpoint.LineageIDEQ(lineageID),
		workflowcheckpoint.CheckpointNamespaceEQ(namespace),
		workflowcheckpoint.CheckpointIDEQ(checkpoint.ID),
	)
	existing, queryErr := query.Only(ctx)
	if queryErr != nil && !ent.IsNotFound(queryErr) {
		return nil, fmt.Errorf("find workflow checkpoint: %w", queryErr)
	}
	if existing == nil {
		pendingJSON := json.RawMessage("[]")
		if writes != nil {
			pendingJSON, err = json.Marshal(*writes)
			if err != nil {
				return nil, fmt.Errorf("encode checkpoint writes: %w", err)
			}
		}
		_, err = s.db.WorkflowCheckpoint.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetWorkflowID(meta.WorkflowID).
			SetExecutionID(meta.RunID).
			SetDefinitionHash(namespace).
			SetLineageID(lineageID).
			SetCheckpointNamespace(namespace).
			SetCheckpointID(checkpoint.ID).
			SetParentCheckpointID(checkpoint.ParentCheckpointID).
			SetCheckpoint(checkpointJSON).
			SetMetadata(metadataJSON).
			SetPendingWrites(pendingJSON).
			SetCheckpointTs(timestamp).
			Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) {
				return s.store(ctx, config, checkpoint, metadata, writes)
			}
			return nil, fmt.Errorf("create workflow checkpoint: %w", err)
		}
	} else {
		update := s.db.WorkflowCheckpoint.UpdateOneID(existing.ID).
			SetWorkflowID(meta.WorkflowID).
			SetExecutionID(meta.RunID).
			SetDefinitionHash(namespace).
			SetParentCheckpointID(checkpoint.ParentCheckpointID).
			SetCheckpoint(checkpointJSON).
			SetMetadata(metadataJSON).
			SetCheckpointTs(timestamp).
			AddRevision(1)
		if writes != nil {
			pendingJSON, marshalErr := json.Marshal(*writes)
			if marshalErr != nil {
				return nil, fmt.Errorf("encode checkpoint writes: %w", marshalErr)
			}
			update.SetPendingWrites(pendingJSON)
		}
		if _, err = update.Save(ctx); err != nil {
			return nil, fmt.Errorf("update workflow checkpoint: %w", err)
		}
	}

	if meta.RunID > 0 {
		_, _ = s.db.WorkflowExecution.Update().Where(
			workflowexecution.IDEQ(meta.RunID),
			workflowexecution.TenantIDEQ(tenantID),
		).
			SetRuntimeEngine("trpc_graph").
			SetDefinitionHash(namespace).
			SetCheckpointLineageID(lineageID).
			SetCheckpointNamespace(namespace).
			SetCurrentCheckpointID(checkpoint.ID).
			Save(ctx)
	}
	return trpcgraph.CreateCheckpointConfig(lineageID, checkpoint.ID, namespace), nil
}

func (s *workflowCheckpointSaver) queryOne(
	ctx context.Context,
	config map[string]any,
) (*ent.WorkflowCheckpoint, error) {
	lineageID := trpcgraph.GetLineageID(config)
	if lineageID == "" {
		return nil, errors.New("lineage_id is required")
	}
	query := s.db.WorkflowCheckpoint.Query().Where(
		workflowcheckpoint.TenantIDEQ(s.tenantID(ctx)),
		workflowcheckpoint.LineageIDEQ(lineageID),
	)
	if namespace := trpcgraph.GetNamespace(config); namespace != "" {
		query.Where(workflowcheckpoint.CheckpointNamespaceEQ(namespace))
	}
	if checkpointID := trpcgraph.GetCheckpointID(config); checkpointID != "" {
		query.Where(workflowcheckpoint.CheckpointIDEQ(checkpointID))
	}
	row, err := query.Order(
		workflowcheckpoint.ByCheckpointTs(sql.OrderDesc()),
		workflowcheckpoint.ByID(sql.OrderDesc()),
	).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get workflow checkpoint: %w", err)
	}
	return row, nil
}

func (s *workflowCheckpointSaver) rowToTuple(
	ctx context.Context,
	row *ent.WorkflowCheckpoint,
) (*trpcgraph.CheckpointTuple, error) {
	var checkpoint trpcgraph.Checkpoint
	if err := json.Unmarshal(row.Checkpoint, &checkpoint); err != nil {
		return nil, fmt.Errorf("decode checkpoint %q: %w", row.CheckpointID, err)
	}
	var metadata trpcgraph.CheckpointMetadata
	if err := json.Unmarshal(row.Metadata, &metadata); err != nil {
		return nil, fmt.Errorf("decode checkpoint metadata %q: %w", row.CheckpointID, err)
	}
	var writes []trpcgraph.PendingWrite
	if len(row.PendingWrites) > 0 {
		if err := json.Unmarshal(row.PendingWrites, &writes); err != nil {
			return nil, fmt.Errorf("decode checkpoint writes %q: %w", row.CheckpointID, err)
		}
	}
	var parentConfig map[string]any
	if row.ParentCheckpointID != "" {
		parentNamespace := ""
		parent, err := s.db.WorkflowCheckpoint.Query().Where(
			workflowcheckpoint.TenantIDEQ(row.TenantID),
			workflowcheckpoint.LineageIDEQ(row.LineageID),
			workflowcheckpoint.CheckpointIDEQ(row.ParentCheckpointID),
		).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return nil, fmt.Errorf("find parent checkpoint namespace: %w", err)
		}
		if parent != nil {
			parentNamespace = parent.CheckpointNamespace
		}
		parentConfig = trpcgraph.CreateCheckpointConfig(row.LineageID, row.ParentCheckpointID, parentNamespace)
	}
	return &trpcgraph.CheckpointTuple{
		Config:        trpcgraph.CreateCheckpointConfig(row.LineageID, row.CheckpointID, row.CheckpointNamespace),
		Checkpoint:    &checkpoint,
		Metadata:      &metadata,
		ParentConfig:  parentConfig,
		PendingWrites: writes,
	}, nil
}

func checkpointMetadataMatches(metadata *trpcgraph.CheckpointMetadata, filter *trpcgraph.CheckpointFilter) bool {
	if filter == nil || len(filter.Metadata) == 0 {
		return true
	}
	if metadata == nil || metadata.Extra == nil {
		return false
	}
	for key, expected := range filter.Metadata {
		if actual, ok := metadata.Extra[key]; !ok || fmt.Sprint(actual) != fmt.Sprint(expected) {
			return false
		}
	}
	return true
}

func mergeCheckpointWrites(
	current []trpcgraph.PendingWrite,
	incoming []trpcgraph.PendingWrite,
	requestTaskID string,
) []trpcgraph.PendingWrite {
	merged := append([]trpcgraph.PendingWrite(nil), current...)
	positions := make(map[string]int, len(merged))
	for idx, write := range merged {
		positions[checkpointWriteKey(write)] = idx
	}
	for idx, write := range incoming {
		if write.TaskID == "" {
			write.TaskID = requestTaskID
		}
		if write.Sequence == 0 {
			write.Sequence = int64(idx)
		}
		key := checkpointWriteKey(write)
		if position, ok := positions[key]; ok {
			merged[position] = write
			continue
		}
		positions[key] = len(merged)
		merged = append(merged, write)
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if merged[i].Sequence != merged[j].Sequence {
			return merged[i].Sequence < merged[j].Sequence
		}
		if merged[i].TaskID != merged[j].TaskID {
			return merged[i].TaskID < merged[j].TaskID
		}
		return merged[i].Channel < merged[j].Channel
	})
	return merged
}

func checkpointWriteKey(write trpcgraph.PendingWrite) string {
	return fmt.Sprintf("%s\x00%s\x00%d", write.TaskID, write.Channel, write.Sequence)
}
