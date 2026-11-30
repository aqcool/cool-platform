# frozen_string_literal: true

require "yaml"

root = File.expand_path("..", __dir__)
openapi_path = File.join(root, "gen", "docs", "openapi.yaml")

removed_tags = %w[
  AppService
  FolderService
  MemoryVariableService
  PlaygroundService
  Prompt
  ShortcutCommandService
].freeze

removed_path_patterns = [
  %r{\A/v1/agent-version(?:/|$)},
  %r{\A/v1/agent/(?:copy|move|inner-task-list|templates|get_online_info|publish-|published-|unpublish-)},
  %r{\A/v1/agents/},
  %r{\A/v1/app/},
  %r{\A/v1/plugin-version(?:/|$)},
  %r{\A/v1/plugin/(?:next_version|publish)},
  %r{\A/v1/tool-version(?:/|$)},
  %r{\A/v1/workflow/(?:publish|version|versions)\z}
].freeze

removed_operation_patterns = [
  /\AAgentService_.*(?:Version|Online|Template|Connector)/,
  /\APlugin_.*(?:Version|Publish|NextVersion)/,
  /\AWorkflowService_.*(?:Version|Publish)/,
  /\AWorkflowService_(?:GetWorkflowVersion|ListWorkflowVersions)\z/
].freeze

removed_schema_patterns = [
  /\Amindcore\.v1\..*App.*/,
  /\Amindcore\.v1\.FolderItem\z/,
  /\Amindcore\.v1\.(List|Create|Update|Delete|Get)Folder(Request|Response)?\z/,
  /\Amindcore\.v1\..*DraftBot.*/,
  /\Amindcore\.v1\..*Onboarding.*/,
  /\Amindcore\.v1\..*MemoryVariable.*/,
  /\Amindcore\.v1\..*VariableInstance.*/,
  /\Amindcore\.v1\..*VariablesMeta.*/,
  /\Amindcore\.v1\.Prompt\z/,
  /\Amindcore\.v1\..*ShortcutCommand.*/,
  # 制品历史版本是当前接口，不能与已移除的 Agent/Workflow 发布版本模型一起删除。
  /\Amindcore\.v1\.(?!.*Artifact).*?(?:Version|Online|Connector).*/,
  /\Amindcore\.v1\..*AgentTemplate.*/
].freeze

removed_schema_property_names = %w[
  connectorId
  connectorUid
  currentVersion
  draftDefinition
  onlineStatus
  publishStatus
  publishedVersion
].freeze

doc = YAML.load_file(openapi_path)

paths = doc.fetch("paths", {})
paths.keys.each do |path|
  if removed_path_patterns.any? { |pattern| pattern.match?(path) }
    paths.delete(path)
    next
  end

  item = paths[path]
  next unless item.is_a?(Hash)

  item.keys.each do |method|
    operation = item[method]
    next unless operation.is_a?(Hash)

    tags = Array(operation["tags"])
    operation_id = operation["operationId"].to_s
    if (tags & removed_tags).any? ||
       removed_tags.any? { |tag| operation_id.start_with?("#{tag}_") } ||
       removed_operation_patterns.any? { |pattern| pattern.match?(operation_id) }
      item.delete(method)
    end
  end

  paths.delete(path) if item.empty?
end

doc["tags"] = Array(doc["tags"]).reject { |tag| removed_tags.include?(tag["name"]) }

schemas = doc.dig("components", "schemas")
if schemas.is_a?(Hash)
  schemas.keys.each do |name|
    schemas.delete(name) if removed_schema_patterns.any? { |pattern| pattern.match?(name) }
  end

  schemas.each_value do |schema|
    properties = schema["properties"]
    next unless properties.is_a?(Hash)

    removed_schema_property_names.each { |property_name| properties.delete(property_name) }
  end
end

refs = []
walk = lambda do |value|
  case value
  when Hash
    ref = value["$ref"]
    refs << ref.sub("#/components/schemas/", "") if ref.is_a?(String) && ref.start_with?("#/components/schemas/")
    value.each_value { |child| walk.call(child) }
  when Array
    value.each { |child| walk.call(child) }
  end
end
walk.call(doc)

if schemas.is_a?(Hash)
  missing = refs.uniq.reject { |name| schemas.key?(name) }
  unless missing.empty?
    warn "Dangling OpenAPI schema references after MindCore filter: #{missing.join(", ")}"
    exit 1
  end
end

File.write(openapi_path, YAML.dump(doc))
