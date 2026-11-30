import { mindcoreAlova } from '@/api/shared/alova';

export interface App {
  id: string;
  tenant_id: string;
  folder_id: string;
  name: string;
  description: string;
  icon_uri: string;
  owner_id: string;
  status: number;
  default_workflow_id: string;
  published_version: number;
  created_at: string;
  updated_at: string;
}

export interface AppSet {
  items: App[];
  total: number;
}

export interface AppPublishRecord {
  id: string;
  app_id: string;
  version_number: string;
  status: number;
  description: string;
  published_by: string;
  published_at: string;
}

export interface AppPublishRecordSet {
  items: AppPublishRecord[];
  total: number;
}

export interface PublishAppResponse {
  publish_record_id: string;
}

export function CreateApp(params: {
  folder_id?: number;
  name: string;
  description?: string;
  icon_uri?: string;
  default_workflow_id?: number;
}) {
  return mindcoreAlova.Post<App>('/v1/app/create', params);
}

export function GetApp(id: string | number) {
  return mindcoreAlova.Get<App>('/v1/app/detail', { params: { id } });
}

export function UpdateApp(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    icon_uri?: string;
    default_workflow_id?: number;
  }
) {
  return mindcoreAlova.Post<App>('/v1/app/update', { id, ...params });
}

export function ListApps(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<AppSet>('/v1/app/list', { params });
}

export function DeleteApp(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/app/delete', { id });
}

export function PublishApp(
  id: string | number,
  params: { version_number?: string; description?: string }
) {
  return mindcoreAlova.Post<PublishAppResponse>('/v1/app/publish', { id, ...params });
}

export function GetAppPublishRecord(id: string | number, recordId: string | number) {
  return mindcoreAlova.Get<AppPublishRecord>('/v1/app/publish-record', {
    params: { id, record_id: recordId },
  });
}

export interface AppReleaseRecord {
  id: string;
  app_id: string;
  version: string;
  workflow_id?: string;
  workflow_version?: number;
  change_log?: string;
  published_at?: string;
}

export function ListAppReleases(
  appId: string | number,
  params?: { page?: number; page_size?: number }
) {
  return mindcoreAlova.Get<{ items: AppReleaseRecord[]; total: number }>('/v1/app/releases', {
    params: { app_id: appId, ...params },
  });
}

export function CopyApp(params: {
  app_id: string | number;
  name: string;
  description?: string;
  icon_uri?: string;
}) {
  return mindcoreAlova.Post<App>('/v1/app/copy', params);
}

export function GetOnlineAppData(appId: string | number, version?: string) {
  return mindcoreAlova.Get<{
    data: {
      app_id: string | number;
      name: string;
      description: string;
      version: string;
      icon_uri: string;
      default_workflow_id: string | number;
      workflow_version: number;
    };
  }>('/v1/app/online', { params: { app_id: appId, version } });
}

export function ListAppConversationTemplates(appId: string | number, onlineOnly = false) {
  return mindcoreAlova.Get<{
    items: Array<{
      id: string | number;
      app_id: string | number;
      template_name: string;
      template_json: string;
      is_online: boolean;
    }>;
  }>('/v1/app/conversation-templates', {
    params: { app_id: appId, online_only: onlineOnly },
  });
}

export function SaveAppConversationTemplate(params: {
  app_id: string | number;
  id?: string | number;
  template_name: string;
  template_json: string;
}) {
  return mindcoreAlova.Post<{
    id: string | number;
    template_name: string;
    template_json: string;
  }>('/v1/app/conversation-template/save', params);
}

export function DeleteAppConversationTemplate(appId: string | number, id: string | number) {
  return mindcoreAlova.Post<void>('/v1/app/conversation-template/delete', {
    app_id: appId,
    id,
  });
}
