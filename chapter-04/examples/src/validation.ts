import { z } from "zod";

export const UserSchema = z.object({
  id: z.number(),
  name: z.string(),
});

export type ZodUser = z.infer<typeof UserSchema>;

export function parseUser(raw: unknown) {
  return UserSchema.safeParse(raw);
}
