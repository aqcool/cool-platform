import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateAttributeSchemaRequest,
  ListAttributeSchemasResponse,
  UpdateAttributeSchemaRequest,
  UserAttributeSchema,
} from '../../types/polaris/v1/attribute_schema';

export function listAttributeSchemas() {
  return polarisAlova.Get<ListAttributeSchemasResponse>('/v1/attribute-schemas');
}

export function createAttributeSchema(data: Partial<CreateAttributeSchemaRequest>) {
  return polarisAlova.Post<UserAttributeSchema>('/v1/attribute-schemas', data);
}

export function updateAttributeSchema(id: ApiIdInput, data: Partial<UpdateAttributeSchemaRequest>) {
  return polarisAlova.Post<UserAttributeSchema>(`/v1/attribute-schemas/${id}`, data);
}

export function deleteAttributeSchema(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/attribute-schemas/${id}/delete`, {});
}
