import { z } from "zod";

// マップの情報（設計書「マップの情報を取る」の success）。map は「公開の情報を置く・消す」で PC が置いた map と同じ形
const mapVideoSchema = z.object({
  id: z.string(),
  title: z.string(),
  parent_video_id: z.string().nullable(),
  cut_time_ms: z.number().int().nullable(),
  term: z.string().nullable(),
  duration_ms: z.number().int(),
  youtube_video_id: z.string(),
  start_image_hash: z.string().nullable(),
  cut_image_hash: z.string().nullable(),
});

export const mapResponseSchema = z.object({
  map: z.object({
    name: z.string(),
    videos: z.array(mapVideoSchema),
  }),
});

export type MapResponse = z.infer<typeof mapResponseSchema>;
export type MapVideo = z.infer<typeof mapVideoSchema>;
