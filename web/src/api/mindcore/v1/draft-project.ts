import { postEnvelope } from './envelope';

export interface DraftProjectBasicInfo {
  id: number;
  name: string;
  description: string;
  icon_uri: string;
  status: number;
  default_workflow_id?: number;
  published_version?: number;
}

export interface ProjectInnerTask {
  task_id: number;
  id?: number;
  name?: string;
  description?: string;
  status?: number;
}

/** POST /v1/intelligence_api/draft_project/create */
export function CreateDraftProject(params: { name: string; description?: string; icon_uri?: string }) {
  return postEnvelope<{ project_id: number }>('/v1/intelligence_api/draft_project/create', params);
}

export function UpdateDraftProject(params: {
  project_id: number;
  name?: string;
  description?: string;
  icon_uri?: string;
  default_workflow_id?: number;
}) {
  return postEnvelope<{ project_id: number }>('/v1/intelligence_api/draft_project/update', params);
}

export function DeleteDraftProject(projectId: string | number) {
  return postEnvelope<Record<string, never>>('/v1/intelligence_api/draft_project/delete', {
    project_id: Number(projectId),
  });
}

export function CopyDraftProject(projectId: string | number, name: string, description?: string) {
  return postEnvelope<{ project_id: number }>('/v1/intelligence_api/draft_project/copy', {
    project_id: Number(projectId),
    name,
    description,
  });
}

export function ListDraftProjectInnerTasks(projectId: string | number) {
  return postEnvelope<{ task_list: ProjectInnerTask[] }>(
    '/v1/intelligence_api/draft_project/inner_task_list',
    { project_id: Number(projectId) },
  );
}

export function PublishDraftProject(
  projectId: string | number,
  params: { version_number?: string; description?: string } = {},
) {
  return postEnvelope<{ publish_record_id: number }>('/v1/intelligence_api/publish/publish_project', {
    project_id: Number(projectId),
    version_number: params.version_number,
    description: params.description,
  });
}

export function ListDraftProjectPublishRecords(projectId: string | number) {
  return postEnvelope<{ record_list: unknown[] }>('/v1/intelligence_api/publish/publish_record_list', {
    project_id: Number(projectId),
  });
}

export function ListDraftProjectPublishConnectors(projectId: string | number) {
  return postEnvelope<{ connector_list: unknown[] }>('/v1/intelligence_api/publish/connector_list', {
    project_id: Number(projectId),
  });
}

export function CheckDraftProjectVersionNumber(projectId: string | number, versionNumber: string) {
  return postEnvelope<{ valid: boolean; message?: string }>(
    '/v1/intelligence_api/publish/check_version_number',
    { project_id: Number(projectId), version_number: versionNumber },
  );
}

export function GetDraftProjectInfo(projectId: string | number) {
  return postEnvelope<{
    basic_info: DraftProjectBasicInfo;
    publish_info: { has_published: boolean };
  }>('/v1/intelligence_api/search/get_draft_intelligence_info', {
    intelligence_id: Number(projectId),
  });
}

export function ListDraftProjects() {
  return postEnvelope<{ intelligence_list: { id: number; name: string; type: string }[] }>(
    '/v1/intelligence_api/search/get_draft_intelligence_list',
    {},
  );
}

export function ListRecentlyEditedProjects() {
  return postEnvelope<{ intelligence_list: { id: number; name: string; type: string }[] }>(
    '/v1/intelligence_api/search/get_recently_edit_intelligence',
    {},
  );
}
