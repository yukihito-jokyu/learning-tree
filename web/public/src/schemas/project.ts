import { z } from "zod";

// GET /pub/projects の答え（設計書「公開中のプロジェクトの一覧を取る」）。項目の名前は答えのとおり snake_case
export const projectListSchema = z.object({
  projects: z.array(
    z.object({
      name: z.string(),
      slug: z.string(),
      video_count: z.number().int(),
    }),
  ),
});

export type ProjectList = z.infer<typeof projectListSchema>;
export type ProjectSummary = ProjectList["projects"][number];
