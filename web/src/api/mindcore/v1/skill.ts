import { mindcoreAlova } from '@/api/shared/alova';

export interface Skill {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  content: string;
  docs_json: string;
  status: number | string;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface SkillSet {
  items: Skill[];
  total: number;
}

type ListParams = { page?: number; page_size?: number; filter?: string; order_by?: string };

export function CreateSkill(params: Partial<Skill> & Pick<Skill, 'name' | 'content'>) {
  return mindcoreAlova.Post<Skill>('/mindcore/v1/skill/create', params);
}

export function GetSkill(id: string | number) {
  return mindcoreAlova.Get<Skill>('/mindcore/v1/skill/detail', { params: { id } });
}

export function UpdateSkill(id: string | number, params: Partial<Skill>) {
  return mindcoreAlova.Post<Skill>('/mindcore/v1/skill/update', { id, ...params });
}

export function ListSkills(params?: ListParams) {
  return mindcoreAlova.Get<SkillSet>('/mindcore/v1/skill/list', { params });
}

export function DeleteSkill(id: string | number) {
  return mindcoreAlova.Post<Skill>('/mindcore/v1/skill/delete', { id });
}
