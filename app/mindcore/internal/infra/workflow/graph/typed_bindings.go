package graph

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var workflowTemplateVariablePattern = regexp.MustCompile(`\{\{\.([A-Za-z_][A-Za-z0-9_]*)\}\}`)

type requiredTypedBinding struct {
	Field       string
	DisplayName string
	Template    bool
}

// TypedInputBindingIssues reports current authoring fields that still depend
// on a naked display variable. The current write and runtime gates reject
// these definitions until the editor records stable references.
func TypedInputBindingIssues(g *Graph) []string {
	if g == nil {
		return nil
	}
	var issues []string
	for _, nodeID := range sortedNodeIDs(g) {
		node := g.Nodes[nodeID]
		for field, segments := range node.InputSegments {
			for _, segment := range segments {
				if segment.Kind != "text" {
					continue
				}
				for _, name := range templateVariableNames(segment.Text) {
					issues = append(issues, fmt.Sprintf(
						"node %s field %s variable %q is a display token without a structured reference segment",
						node.ID,
						field,
						name,
					))
				}
			}
		}
		directIndexes := make(map[string]int)
		templateIndexes := make(map[string]int)
		for _, required := range requiredTypedBindings(node) {
			if strings.TrimSpace(required.DisplayName) == "" {
				issues = append(issues, fmt.Sprintf(
					"node %s field %s has no selected upstream input",
					node.ID,
					required.Field,
				))
				continue
			}
			if required.Template {
				index := templateIndexes[required.Field]
				templateIndexes[required.Field] = index + 1
				if index < templateReferenceCount(node.InputSegments[required.Field]) {
					continue
				}
			} else {
				index := directIndexes[required.Field]
				directIndexes[required.Field] = index + 1
				if index < len(node.InputBindings[required.Field]) {
					continue
				}
			}
			issues = append(issues, fmt.Sprintf(
				"node %s field %s variable %q has no stable input binding",
				node.ID,
				required.Field,
				required.DisplayName,
			))
		}
	}
	sort.Strings(issues)
	return issues
}

func requiredTypedBindings(node *Node) []requiredTypedBinding {
	if node == nil {
		return nil
	}
	var required []requiredTypedBinding
	addDirect := func(field string) {
		required = append(required, requiredTypedBinding{Field: field, DisplayName: dataString(node.Data, field)})
	}
	addTemplate := func(field string) {
		for _, name := range templateVariableNames(node.Data[field]) {
			required = append(required, requiredTypedBinding{Field: field, DisplayName: name, Template: true})
		}
	}
	addMapping := func(field string) {
		mapping, _ := node.Data[field].(map[string]any)
		keys := make([]string, 0, len(mapping))
		for key := range mapping {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			name := strings.TrimSpace(fmt.Sprint(mapping[key]))
			if mapping[key] == nil {
				name = ""
			}
			required = append(required, requiredTypedBinding{
				Field:       field + "." + key,
				DisplayName: name,
			})
		}
	}

	switch node.Type {
	case "end":
		addDirect("output_variable")
	case "llm", "agent":
		addTemplate("system_prompt")
		addTemplate("user_prompt_template")
	case "prompt_template":
		addTemplate("template")
	case "knowledge_retrieval":
		addDirect("query_variable")
	case "knowledge_indexer":
		addDirect("content_variable")
		addTemplate("item_title")
	case "knowledge_deleter":
		if dataString(node.Data, "item_id") == "" {
			addDirect("item_id_variable")
		}
	case "json_stringify", "json_parser":
		addDirect("input_variable")
	case "text_processor":
		operation := dataString(node.Data, "operation")
		if operation == "" {
			operation = "concat"
		}
		template := dataString(node.Data, "template")
		if operation == "template" || ((operation == "concat" || operation == "join") && template != "") {
			addTemplate("template")
		} else if operation == "concat" || operation == "join" {
			addStringListBindings(&required, node.Data["input_variables"], "input_variables")
		} else {
			addDirect("input_variable")
		}
	case "http":
		addTemplate("url")
		addTemplate("headers")
		addTemplate("body")
	case "code", "sub_workflow":
		addMapping("input_variables")
	case "database":
		addTemplate("filter")
	case "plugin":
		addTemplate("parameters")
		addTemplate("parameters_json")
	case "variable_aggregator":
		addVariableAggregatorBindings(&required, node.Data["variables"])
	case "variable_assign":
		assignments, _ := node.Data["assignments"].([]any)
		for index, raw := range assignments {
			assignment, _ := raw.(map[string]any)
			if assignment == nil {
				continue
			}
			assignmentID := strings.TrimSpace(fmt.Sprint(assignment["id"]))
			if assignment["id"] == nil || assignmentID == "" {
				assignmentID = fmt.Sprint(index)
			}
			if name := strings.TrimSpace(fmt.Sprint(assignment["source_variable"])); name != "" {
				required = append(required, requiredTypedBinding{
					Field:       fmt.Sprintf("assignments.%s.source_variable", assignmentID),
					DisplayName: name,
				})
			}
			for _, name := range templateVariableNames(assignment["expression"]) {
				required = append(required, requiredTypedBinding{
					Field:       fmt.Sprintf("assignments.%s.expression", assignmentID),
					DisplayName: name,
					Template:    true,
				})
			}
		}
	case "condition":
		conditions, _ := node.Data["conditions"].([]any)
		for index, raw := range conditions {
			condition, _ := raw.(map[string]any)
			if condition == nil {
				continue
			}
			identity := conditionBindingIdentity(condition, index)
			field := fmt.Sprintf("conditions.%s.variable", identity)
			required = append(required, requiredTypedBinding{
				Field:       field,
				DisplayName: dataString(condition, "variable"),
			})
			valueField := fmt.Sprintf("conditions.%s.value", identity)
			for _, name := range templateVariableNames(condition["value"]) {
				required = append(required, requiredTypedBinding{
					Field:       valueField,
					DisplayName: name,
					Template:    true,
				})
			}
		}
	case "question_classifier":
		addDirect("question_variable")
	case "loop":
		switch dataString(node.Data, "loop_type") {
		case "forEach":
			addDirect("items_variable")
		case "while":
			initialField := "initial_condition_variable"
			if strings.TrimSpace(dataString(node.Data, initialField)) == "" {
				initialField = "condition_variable"
			}
			addDirect(initialField)
			addDirect("loop_condition_variable")
		}
	}
	return uniqueRequiredTypedBindings(required)
}

func conditionBindingIdentity(condition map[string]any, index int) string {
	for _, key := range []string{"id", "branch"} {
		if value := strings.TrimSpace(fmt.Sprint(condition[key])); condition[key] != nil && value != "" {
			return value
		}
	}
	return fmt.Sprintf("condition-%d", index+1)
}

func addVariableAggregatorBindings(required *[]requiredTypedBinding, value any) {
	values, ok := value.([]any)
	if !ok {
		if stringsValues, stringsOK := value.([]string); stringsOK {
			addStringListBindings(required, stringsValues, "variables")
			return
		}
	}
	if len(values) == 0 {
		*required = append(*required, requiredTypedBinding{Field: "variables"})
		return
	}
	structured := false
	for index, raw := range values {
		entry, entryOK := raw.(map[string]any)
		if !entryOK {
			continue
		}
		structured = true
		id := strings.TrimSpace(fmt.Sprint(entry["id"]))
		if entry["id"] == nil {
			id = ""
		}
		field := fmt.Sprintf("variables.%s", id)
		if id == "" {
			field = fmt.Sprintf("variables.<missing-%d>", index+1)
		}
		source := strings.TrimSpace(fmt.Sprint(entry["source"]))
		if entry["source"] == nil {
			source = ""
		}
		*required = append(*required, requiredTypedBinding{Field: field, DisplayName: source})
	}
	if structured {
		return
	}
	addStringListBindings(required, values, "variables")
}

func addStringListBindings(required *[]requiredTypedBinding, value any, field string) {
	values, ok := value.([]any)
	if !ok {
		if stringsValues, stringsOK := value.([]string); stringsOK {
			values = make([]any, 0, len(stringsValues))
			for _, item := range stringsValues {
				values = append(values, item)
			}
		}
	}
	added := 0
	for _, raw := range values {
		if name := strings.TrimSpace(fmt.Sprint(raw)); name != "" {
			*required = append(*required, requiredTypedBinding{Field: field, DisplayName: name})
			added++
		}
	}
	if added == 0 {
		*required = append(*required, requiredTypedBinding{Field: field})
	}
}

func templateVariableNames(value any) []string {
	var names []string
	var walk func(any)
	walk = func(current any) {
		switch typed := current.(type) {
		case string:
			for _, match := range workflowTemplateVariablePattern.FindAllStringSubmatch(typed, -1) {
				names = append(names, match[1])
			}
		case []any:
			for _, item := range typed {
				walk(item)
			}
		case map[string]any:
			for _, item := range typed {
				walk(item)
			}
		}
	}
	walk(value)
	sort.Strings(names)
	return uniqueStrings(names)
}

func templateReferenceCount(segments []TemplateSegment) int {
	count := 0
	for _, segment := range segments {
		if segment.Kind == "reference" && segment.Reference != nil {
			count++
		}
	}
	return count
}

func uniqueRequiredTypedBindings(values []requiredTypedBinding) []requiredTypedBinding {
	seen := make(map[string]struct{}, len(values))
	result := make([]requiredTypedBinding, 0, len(values))
	for _, value := range values {
		key := value.Field + "\x00" + value.DisplayName
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueStrings(values []string) []string {
	result := values[:0]
	for index, value := range values {
		if index == 0 || value != values[index-1] {
			result = append(result, value)
		}
	}
	return result
}
