import { z } from 'zod'

export const tenantSchema = z.object({
  id: z.string().or(z.number()),
  name: z.string(),
  slug: z.string(),
  logo: z.string().optional().default(''),
  type: z.number(),
  status: z.number(),
  max_users: z.number(),
  max_storage: z.number(),
  expire_at: z.string().optional().default(''),
  remark: z.string().optional().default(''),
})

export type TenantForm = z.infer<typeof tenantSchema>

export function newTenant(data?: Partial<TenantForm>): TenantForm {
  return tenantSchema.parse({
    id: 0,
    name: '',
    slug: '',
    logo: '',
    type: 1,
    status: 1,
    max_users: 100,
    max_storage: 10,
    expire_at: '',
    remark: '',
    ...data,
  })
}
