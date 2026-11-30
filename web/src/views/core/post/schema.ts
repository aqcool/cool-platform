import { z } from 'zod'

export const postSchema = z.object({
  id: z.string().or(z.number()),
  name: z.string(),
  code: z.string(),
  status: z.number(),
  sort: z.number(),
  remark: z.string().optional().default(''),
})

export type Post = z.infer<typeof postSchema>

export function newPost(data?: Partial<Post>): Post {
  return postSchema.parse({
    id: 0,
    name: '',
    code: '',
    status: 1,
    sort: 10,
    remark: '',
    ...data,
  })
}
