import { mindcoreAlova } from '../../shared/alova';
export type FavoriteResourceType = 'agent' | 'prompt_template' | 'skill' | 'knowledge';
export interface Favorite {
  resource_id: string;
  resource_type: FavoriteResourceType;
  name: string;
  description: string;
  available: boolean;
  created_at: string;
}
export function ListFavorites(
  params: {
    page?: number;
    page_size?: number;
    keyword?: string;
    resource_type?: FavoriteResourceType;
  } = {}
) {
  return mindcoreAlova.Get<{ items: Favorite[]; total: number }>('/mindcore/v1/favorite/list', {
    params,
    cacheFor: null,
  });
}
export function GetFavorite(resource_type: FavoriteResourceType, resource_id: string) {
  return mindcoreAlova.Get<{ favorited: boolean }>('/mindcore/v1/favorite/detail', {
    params: { resource_type, resource_id },
    cacheFor: null,
  });
}
export function SetFavorite(
  resource_type: FavoriteResourceType,
  resource_id: string,
  favorited: boolean
) {
  return mindcoreAlova.Post<{ favorited: boolean }>('/mindcore/v1/favorite/set', {
    resource_type,
    resource_id,
    favorited,
  });
}
