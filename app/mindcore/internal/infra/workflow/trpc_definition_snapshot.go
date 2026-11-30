package workflow

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	workflowgraph "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

const trpcDefinitionBundleFormat = "mindcore.workflow.bundle/v1"

type trpcDefinitionBundleEntry struct {
	WorkflowID int64  `json:"workflow_id"`
	Definition string `json:"definition"`
}

type trpcDefinitionBundle struct {
	Format         string                      `json:"format"`
	RootWorkflowID int64                       `json:"root_workflow_id,omitempty"`
	RootDefinition string                      `json:"root_definition"`
	Workflows      []trpcDefinitionBundleEntry `json:"workflows,omitempty"`
	DefinitionHash string                      `json:"definition_hash"`
}

// TRPCDefinitionSnapshotInfo describes the immutable definition envelope used
// by a typed workflow run. Definitions contains resolved child workflow assets
// keyed by workflow ID; the root definition remains separate so a child can
// legally reference another child with the same local node IDs.
type TRPCDefinitionSnapshotInfo struct {
	RootWorkflowID int64
	RootDefinition string
	Definitions    map[int64]string
	DefinitionHash string
	Snapshot       string
}

// TRPCDefinitionSnapshotPlan is the recovery view of a complete immutable
// workflow tree. A sub_workflow node is not classified as an opaque external
// mutation: its resolved child definition contributes its actual node effects
// and recovery policy to the parent plan.
type TRPCDefinitionSnapshotPlan struct {
	DefinitionHash   string
	Compilable       bool
	HasExternalCalls bool
	HasSideEffects   bool
	CrashRecovery    workflowgraph.CrashRecoveryPolicy
	RecoveryWarnings []string
}

// InspectTRPCDefinitionSnapshot validates either a plain typed definition or
// a composite subgraph bundle. It is shared by execution and resume guards so
// checkpoints can never be resumed against a newly edited child workflow.
func InspectTRPCDefinitionSnapshot(snapshot string) (*TRPCDefinitionSnapshotInfo, error) {
	return inspectTRPCDefinitionSnapshot(snapshot, 0)
}

// RootTRPCDefinitionSnapshot unwraps a composite bundle while leaving plain
// typed definitions untouched.
func RootTRPCDefinitionSnapshot(snapshot string) (string, error) {
	trimmed := strings.TrimSpace(snapshot)
	var envelope struct {
		Format string `json:"format"`
	}
	if json.Unmarshal([]byte(trimmed), &envelope) != nil || envelope.Format != trpcDefinitionBundleFormat {
		return snapshot, nil
	}
	info, err := InspectTRPCDefinitionSnapshot(trimmed)
	if err != nil {
		return "", err
	}
	return info.RootDefinition, nil
}

// AnalyzeTRPCDefinitionSnapshot recursively analyzes the root graph and every
// referenced child graph in a frozen snapshot. It is the authoritative guard
// for automatic checkpoint recovery; checking only the root definition would
// miss side effects performed inside a child GraphAgent.
func AnalyzeTRPCDefinitionSnapshot(snapshot string) (*TRPCDefinitionSnapshotPlan, error) {
	info, err := InspectTRPCDefinitionSnapshot(snapshot)
	if err != nil {
		return nil, err
	}
	plan := &TRPCDefinitionSnapshotPlan{
		DefinitionHash: info.DefinitionHash,
		Compilable:     true,
		CrashRecovery:  workflowgraph.CrashRecoveryAutomatic,
	}
	memo := make(map[int64]*TRPCDefinitionSnapshotPlan)
	if err := analyzeTRPCDefinitionTree(plan, info.RootWorkflowID, info.RootDefinition, info.Definitions, nil, memo); err != nil {
		return nil, err
	}
	return plan, nil
}

func analyzeTRPCDefinitionTree(
	target *TRPCDefinitionSnapshotPlan,
	workflowID int64,
	definition string,
	definitions map[int64]string,
	stack []int64,
	memo map[int64]*TRPCDefinitionSnapshotPlan,
) error {
	if workflowID > 0 {
		for _, ancestorID := range stack {
			if ancestorID == workflowID {
				cycle := append(append([]int64{}, stack...), workflowID)
				return fmt.Errorf("sub-workflow cycle detected: %v", cycle)
			}
		}
		if cached, ok := memo[workflowID]; ok {
			mergeTRPCDefinitionSnapshotPlan(target, cached)
			return nil
		}
		stack = append(append([]int64{}, stack...), workflowID)
	}

	graphPlan, err := workflowgraph.AnalyzeTRPCGraphDefinition(definition)
	if err != nil {
		return fmt.Errorf("analyze workflow %d definition: %w", workflowID, err)
	}
	current := &TRPCDefinitionSnapshotPlan{
		Compilable:    graphPlan.Compilable,
		CrashRecovery: workflowgraph.CrashRecoveryAutomatic,
	}
	parsed, err := workflowgraph.Parse(definition)
	if err != nil {
		return fmt.Errorf("parse workflow %d definition: %w", workflowID, err)
	}
	for _, mapping := range graphPlan.NodeMappings {
		if mapping.NodeType == "sub_workflow" {
			node := parsed.Nodes[mapping.NodeID]
			childID, ok := workflowruntime.DataInt64(node.Data, "workflow_id")
			if !ok || childID <= 0 {
				return fmt.Errorf("sub_workflow node %s in workflow %d is missing workflow_id", mapping.NodeID, workflowID)
			}
			childDefinition, exists := definitions[childID]
			if !exists {
				return fmt.Errorf("workflow definition bundle is missing sub-workflow %d referenced by node %s", childID, mapping.NodeID)
			}
			if err := analyzeTRPCDefinitionTree(current, childID, childDefinition, definitions, stack, memo); err != nil {
				return err
			}
			continue
		}
		applyTRPCDefinitionMapping(current, workflowID, mapping)
	}
	if workflowID > 0 {
		memo[workflowID] = cloneTRPCDefinitionSnapshotPlan(current)
	}
	mergeTRPCDefinitionSnapshotPlan(target, current)
	return nil
}

func applyTRPCDefinitionMapping(target *TRPCDefinitionSnapshotPlan, workflowID int64, mapping workflowgraph.RuntimeMapping) {
	if target == nil {
		return
	}
	if trpcRecoverySeverity(mapping.Recovery) > trpcRecoverySeverity(target.CrashRecovery) {
		target.CrashRecovery = mapping.Recovery
	}
	switch mapping.Effect {
	case workflowgraph.RuntimeEffectMeteredExternal, workflowgraph.RuntimeEffectExternalRead:
		target.HasExternalCalls = true
	case workflowgraph.RuntimeEffectSideEffect:
		target.HasExternalCalls = true
		target.HasSideEffects = true
	}
	if mapping.Recovery != workflowgraph.CrashRecoveryAutomatic {
		target.RecoveryWarnings = append(target.RecoveryWarnings, fmt.Sprintf(
			"workflow %d node %s (%s) crash recovery policy is %s (%s)",
			workflowID,
			mapping.NodeID,
			mapping.NodeType,
			mapping.Recovery,
			mapping.Effect,
		))
	}
}

func mergeTRPCDefinitionSnapshotPlan(target, child *TRPCDefinitionSnapshotPlan) {
	if target == nil || child == nil {
		return
	}
	target.Compilable = target.Compilable && child.Compilable
	target.HasExternalCalls = target.HasExternalCalls || child.HasExternalCalls
	target.HasSideEffects = target.HasSideEffects || child.HasSideEffects
	if trpcRecoverySeverity(child.CrashRecovery) > trpcRecoverySeverity(target.CrashRecovery) {
		target.CrashRecovery = child.CrashRecovery
	}
	target.RecoveryWarnings = append(target.RecoveryWarnings, child.RecoveryWarnings...)
}

func cloneTRPCDefinitionSnapshotPlan(plan *TRPCDefinitionSnapshotPlan) *TRPCDefinitionSnapshotPlan {
	if plan == nil {
		return nil
	}
	cloned := *plan
	cloned.RecoveryWarnings = append([]string{}, plan.RecoveryWarnings...)
	return &cloned
}

func trpcRecoverySeverity(policy workflowgraph.CrashRecoveryPolicy) int {
	switch policy {
	case workflowgraph.CrashRecoveryAutomatic:
		return 0
	case workflowgraph.CrashRecoveryInterruptOnly:
		return 1
	default:
		return 2
	}
}

func inspectTRPCDefinitionSnapshot(snapshot string, rootWorkflowID int64) (*TRPCDefinitionSnapshotInfo, error) {
	trimmed := strings.TrimSpace(snapshot)
	if trimmed == "" {
		return nil, fmt.Errorf("workflow definition snapshot is empty")
	}

	var envelope struct {
		Format string `json:"format"`
	}
	if json.Unmarshal([]byte(trimmed), &envelope) == nil && envelope.Format == trpcDefinitionBundleFormat {
		var bundle trpcDefinitionBundle
		if err := json.Unmarshal([]byte(trimmed), &bundle); err != nil {
			return nil, fmt.Errorf("decode workflow definition bundle: %w", err)
		}
		definitions := make(map[int64]string, len(bundle.Workflows))
		for _, entry := range bundle.Workflows {
			if entry.WorkflowID <= 0 {
				return nil, fmt.Errorf("workflow definition bundle contains invalid workflow id %d", entry.WorkflowID)
			}
			if _, duplicate := definitions[entry.WorkflowID]; duplicate {
				return nil, fmt.Errorf("workflow definition bundle contains duplicate workflow %d", entry.WorkflowID)
			}
			definitions[entry.WorkflowID] = entry.Definition
		}
		hash, err := compositeTRPCDefinitionHash(bundle.RootWorkflowID, bundle.RootDefinition, definitions)
		if err != nil {
			return nil, err
		}
		if bundle.DefinitionHash == "" || bundle.DefinitionHash != hash {
			return nil, fmt.Errorf("workflow definition bundle hash mismatch")
		}
		return &TRPCDefinitionSnapshotInfo{
			RootWorkflowID: bundle.RootWorkflowID,
			RootDefinition: bundle.RootDefinition,
			Definitions:    definitions,
			DefinitionHash: hash,
			Snapshot:       trimmed,
		}, nil
	}

	hash, err := semanticTRPCDefinitionHash(trimmed)
	if err != nil {
		return nil, err
	}
	return &TRPCDefinitionSnapshotInfo{
		RootWorkflowID: rootWorkflowID,
		RootDefinition: trimmed,
		Definitions:    map[int64]string{},
		DefinitionHash: hash,
		Snapshot:       trimmed,
	}, nil
}

func newTRPCDefinitionSnapshot(rootWorkflowID int64, rootDefinition string, definitions map[int64]string) (*TRPCDefinitionSnapshotInfo, error) {
	if len(definitions) == 0 {
		return inspectTRPCDefinitionSnapshot(rootDefinition, rootWorkflowID)
	}
	hash, err := compositeTRPCDefinitionHash(rootWorkflowID, rootDefinition, definitions)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(definitions))
	for workflowID := range definitions {
		ids = append(ids, workflowID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	entries := make([]trpcDefinitionBundleEntry, 0, len(ids))
	for _, workflowID := range ids {
		entries = append(entries, trpcDefinitionBundleEntry{
			WorkflowID: workflowID,
			Definition: definitions[workflowID],
		})
	}
	bundle := trpcDefinitionBundle{
		Format:         trpcDefinitionBundleFormat,
		RootWorkflowID: rootWorkflowID,
		RootDefinition: rootDefinition,
		Workflows:      entries,
		DefinitionHash: hash,
	}
	encoded, err := json.Marshal(bundle)
	if err != nil {
		return nil, fmt.Errorf("encode workflow definition bundle: %w", err)
	}
	return &TRPCDefinitionSnapshotInfo{
		RootWorkflowID: rootWorkflowID,
		RootDefinition: rootDefinition,
		Definitions:    cloneWorkflowDefinitions(definitions),
		DefinitionHash: hash,
		Snapshot:       string(encoded),
	}, nil
}

func compositeTRPCDefinitionHash(rootWorkflowID int64, rootDefinition string, definitions map[int64]string) (string, error) {
	type definitionHash struct {
		WorkflowID int64  `json:"workflow_id"`
		Hash       string `json:"hash"`
	}
	type canonicalBundle struct {
		Format         string           `json:"format"`
		RootWorkflowID int64            `json:"root_workflow_id,omitempty"`
		RootHash       string           `json:"root_hash"`
		Workflows      []definitionHash `json:"workflows,omitempty"`
	}
	rootHash, err := semanticTRPCDefinitionHash(rootDefinition)
	if err != nil {
		return "", fmt.Errorf("compile root workflow definition hash: %w", err)
	}
	ids := make([]int64, 0, len(definitions))
	for workflowID := range definitions {
		ids = append(ids, workflowID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	canonical := canonicalBundle{
		Format:         trpcDefinitionBundleFormat,
		RootWorkflowID: rootWorkflowID,
		RootHash:       rootHash,
	}
	for _, workflowID := range ids {
		hash, hashErr := semanticTRPCDefinitionHash(definitions[workflowID])
		if hashErr != nil {
			return "", fmt.Errorf("compile sub-workflow %d definition hash: %w", workflowID, hashErr)
		}
		canonical.Workflows = append(canonical.Workflows, definitionHash{WorkflowID: workflowID, Hash: hash})
	}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return "", fmt.Errorf("encode canonical workflow definition bundle: %w", err)
	}
	sum := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func semanticTRPCDefinitionHash(definition string) (string, error) {
	parsed, err := workflowgraph.Parse(definition)
	if err != nil {
		return "", err
	}
	return workflowgraph.DefinitionHash(parsed)
}

func cloneWorkflowDefinitions(definitions map[int64]string) map[int64]string {
	cloned := make(map[int64]string, len(definitions))
	for workflowID, definition := range definitions {
		cloned[workflowID] = definition
	}
	return cloned
}

// resolveTRPCSubWorkflowDefinitions recursively resolves every sub_workflow
// asset referenced by rootDefinition so compileCache keys incorporate the
// latest child definitions and invalidate automatically when a child changes.
func resolveTRPCSubWorkflowDefinitions(
	ctx context.Context,
	rootWorkflowID int64,
	rootDefinition string,
	resolve func(context.Context, int64) (string, error),
) (map[int64]string, error) {
	resolved := make(map[int64]string)
	stack := make([]int64, 0, 4)
	if rootWorkflowID > 0 {
		stack = append(stack, rootWorkflowID)
	}
	if err := collectTRPCSubWorkflowDefinitions(ctx, rootDefinition, resolved, stack, resolve); err != nil {
		return nil, err
	}
	return resolved, nil
}

func collectTRPCSubWorkflowDefinitions(
	ctx context.Context,
	definition string,
	resolved map[int64]string,
	stack []int64,
	resolve func(context.Context, int64) (string, error),
) error {
	parsed, err := workflowgraph.Parse(definition)
	if err != nil {
		return err
	}
	nodeIDs := make([]string, 0, len(parsed.Nodes))
	for id := range parsed.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs)
	for _, nodeID := range nodeIDs {
		node := parsed.Nodes[nodeID]
		if node == nil || node.Type != "sub_workflow" {
			continue
		}
		childID, ok := workflowruntime.DataInt64(node.Data, "workflow_id")
		if !ok || childID <= 0 {
			return fmt.Errorf("sub_workflow node %s missing workflow_id", node.ID)
		}
		for _, ancestorID := range stack {
			if ancestorID == childID {
				cycle := append(append([]int64{}, stack...), childID)
				return fmt.Errorf("sub-workflow cycle detected at node %s: %v", node.ID, cycle)
			}
		}
		childDef, exists := resolved[childID]
		if !exists {
			if resolve == nil {
				return fmt.Errorf("sub_workflow node %s requires a compile-time definition resolver", node.ID)
			}
			childDef, err = resolve(ctx, childID)
			if err != nil {
				return fmt.Errorf("resolve sub-workflow %d for node %s: %w", childID, node.ID, err)
			}
			resolved[childID] = childDef
		}
		nextStack := append(append([]int64{}, stack...), childID)
		if err := collectTRPCSubWorkflowDefinitions(ctx, childDef, resolved, nextStack, resolve); err != nil {
			return err
		}
	}
	return nil
}
