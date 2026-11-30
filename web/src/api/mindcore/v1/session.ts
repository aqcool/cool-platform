import { mindcoreAlova } from '@/api/shared/alova';

export interface SessionEvent {
  id: string;
  author: string;
  invocation_id: string;
  content_json: string;
  raw_json: string;
  created_at: string;
}

export interface Session {
  id: string;
  app_name: string;
  user_id: string;
  state_json: string;
  event_count: number;
  events?: SessionEvent[];
  created_at: string;
  updated_at: string;
}

export interface SessionSet {
  items: Session[];
  total: number;
}

export function ListSessions(params?: {
  page?: number;
  page_size?: number;
  only_meta?: boolean;
}) {
  return mindcoreAlova.Get<SessionSet>('/mindcore/v1/session/list', { params });
}

export function GetSession(params: {
  session_id: string;
  event_offset?: number;
  event_limit?: number;
}) {
  return mindcoreAlova.Get<Session>('/mindcore/v1/session/detail', { params });
}

export function DeleteSession(sessionId: string) {
  return mindcoreAlova.Post<{ session_id: string }>('/mindcore/v1/session/delete', {
    session_id: sessionId,
  });
}
