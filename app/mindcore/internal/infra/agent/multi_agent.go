package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	"github.com/go-kratos/kratos/v3/errors"
)

type multiAgentGraph struct {
	Version int                       `json:"version"`
	Nodes   []agentbiz.MultiAgentNode `json:"nodes"`
	Edges   []multiAgentEdge          `json:"edges"`
}

type multiAgentEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// MultiAgentGraphRunner owns the persisted graph format and runtime scheduling.
// Business code supplies the node executor that resolves tenant-scoped assets.
type MultiAgentGraphRunner struct{}

func NewMultiAgentGraphRunner() agentbiz.MultiAgentGraphRunner {
	return &MultiAgentGraphRunner{}
}

func (*MultiAgentGraphRunner) Run(ctx context.Context, raw string, executor agentbiz.MultiAgentNodeExecutor, onLayer func([]agentbiz.MultiAgentNodeExecution) error) ([]agentbiz.MultiAgentNodeExecution, error) {
	if executor == nil {
		return nil, errors.BadRequest("MULTI_AGENT_RUNTIME", "多智能体节点执行器未配置")
	}
	graph, err := parseMultiAgentGraph(raw)
	if err != nil {
		return nil, err
	}
	layers, err := multiAgentExecutionLayers(graph)
	if err != nil {
		return nil, err
	}
	if len(layers) == 0 {
		return nil, errors.BadRequest("MULTI_AGENT_RUNTIME", "多智能体图中没有可运行的智能体节点")
	}

	executions := make([]agentbiz.MultiAgentNodeExecution, 0)
	previousOutputs := make([]string, 0)
	executionIndex := 0
	for layerIndex, layer := range layers {
		layerResults := make([]agentbiz.MultiAgentNodeExecution, len(layer))
		layerErrors := make([]error, len(layer))
		layerCtx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		for index, node := range layer {
			index, node := index, node
			wg.Add(1)
			go func() {
				defer wg.Done()
				layerResults[index], layerErrors[index] = executor(layerCtx, node, index, previousOutputs)
				if layerErrors[index] != nil {
					cancel()
				}
			}()
		}
		wg.Wait()
		cancel()

		for _, runErr := range layerErrors {
			if runErr != nil {
				return nil, runErr
			}
		}
		for index := range layerResults {
			result := layerResults[index]
			result.Node = layer[index]
			result.ParallelLayer = layerIndex + 1
			result.ExecutionIndex = executionIndex
			layerResults[index] = result
			executionIndex++
		}
		if err := onLayer(layerResults); err != nil {
			return nil, err
		}
		for _, result := range layerResults {
			previousOutputs = append(previousOutputs, fmt.Sprintf("%s: %s", result.Name, result.Answer))
			executions = append(executions, result)
		}
	}
	return executions, nil
}

func parseMultiAgentGraph(raw string) (multiAgentGraph, error) {
	var graph multiAgentGraph
	if strings.TrimSpace(raw) == "" {
		return graph, errors.BadRequest("MULTI_AGENT_RUNTIME", "多智能体图为空")
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	if err := decoder.Decode(&graph); err != nil {
		return multiAgentGraph{}, errors.BadRequest("MULTI_AGENT_RUNTIME", "多智能体图不是有效的 JSON")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return multiAgentGraph{}, errors.BadRequest("MULTI_AGENT_RUNTIME", "多智能体图包含多余的 JSON 内容")
	}
	return graph, nil
}

func multiAgentExecutionLayers(graph multiAgentGraph) ([][]agentbiz.MultiAgentNode, error) {
	nodeByID := make(map[string]agentbiz.MultiAgentNode, len(graph.Nodes))
	order := make(map[string]int, len(graph.Nodes))
	for index, node := range graph.Nodes {
		if strings.TrimSpace(node.ID) == "" {
			return nil, errors.BadRequest("MULTI_AGENT_GRAPH", "多智能体图中存在缺少 ID 的节点")
		}
		if _, exists := nodeByID[node.ID]; exists {
			return nil, errors.BadRequest("MULTI_AGENT_GRAPH", fmt.Sprintf("多智能体节点 ID %s 重复", node.ID))
		}
		nodeByID[node.ID] = node
		order[node.ID] = index
	}
	nextBySource := make(map[string][]string, len(graph.Edges))
	for _, edge := range graph.Edges {
		if strings.TrimSpace(edge.Source) == "" || strings.TrimSpace(edge.Target) == "" {
			return nil, errors.BadRequest("MULTI_AGENT_GRAPH", "多智能体图中存在不完整的边")
		}
		if edge.Source != "start" {
			if _, ok := nodeByID[edge.Source]; !ok {
				return nil, errors.BadRequest("MULTI_AGENT_GRAPH", fmt.Sprintf("多智能体边的源节点 %s 不存在", edge.Source))
			}
		}
		if _, ok := nodeByID[edge.Target]; !ok {
			return nil, errors.BadRequest("MULTI_AGENT_GRAPH", fmt.Sprintf("多智能体边的目标节点 %s 不存在", edge.Target))
		}
		nextBySource[edge.Source] = append(nextBySource[edge.Source], edge.Target)
	}

	reachable := map[string]bool{"start": true}
	queue := []string{"start"}
	for len(queue) > 0 {
		source := queue[0]
		queue = queue[1:]
		for _, target := range nextBySource[source] {
			if target == "start" || reachable[target] {
				continue
			}
			reachable[target] = true
			queue = append(queue, target)
		}
	}

	indegree := make(map[string]int)
	depth := map[string]int{"start": 0}
	for id := range reachable {
		if id != "start" {
			indegree[id] = 0
		}
	}
	for source, targets := range nextBySource {
		if !reachable[source] {
			continue
		}
		for _, target := range targets {
			if !reachable[target] || target == "start" {
				continue
			}
			indegree[target]++
		}
	}
	ready := []string{"start"}
	processed := 0
	for len(ready) > 0 {
		source := ready[0]
		ready = ready[1:]
		if source != "start" {
			processed++
		}
		for _, target := range nextBySource[source] {
			if !reachable[target] || target == "start" {
				continue
			}
			if depth[target] < depth[source]+1 {
				depth[target] = depth[source] + 1
			}
			indegree[target]--
			if indegree[target] == 0 {
				ready = append(ready, target)
				sort.SliceStable(ready, func(i, j int) bool { return order[ready[i]] < order[ready[j]] })
			}
		}
	}
	if processed != len(indegree) {
		return nil, errors.BadRequest("MULTI_AGENT_GRAPH", "多智能体图中存在环")
	}

	byDepth := make(map[int][]agentbiz.MultiAgentNode)
	maxDepth := 0
	for id, node := range nodeByID {
		if isRunnableMultiAgentNode(node) && !reachable[id] {
			return nil, errors.BadRequest("MULTI_AGENT_GRAPH", fmt.Sprintf("多智能体节点 %s 无法从起始节点到达", id))
		}
	}
	for id := range reachable {
		if id == "start" {
			continue
		}
		node := nodeByID[id]
		if !isRunnableMultiAgentNode(node) {
			continue
		}
		level := depth[id]
		byDepth[level] = append(byDepth[level], node)
		if level > maxDepth {
			maxDepth = level
		}
	}
	layers := make([][]agentbiz.MultiAgentNode, 0, maxDepth)
	for level := 1; level <= maxDepth; level++ {
		if nodes := byDepth[level]; len(nodes) > 0 {
			sort.SliceStable(nodes, func(i, j int) bool { return order[nodes[i].ID] < order[nodes[j].ID] })
			layers = append(layers, nodes)
		}
	}
	return layers, nil
}

func isRunnableMultiAgentNode(node agentbiz.MultiAgentNode) bool {
	return node.Type == "agent" || node.Type == "agent_ref"
}
