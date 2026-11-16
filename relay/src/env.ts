// 取り次ぎ役の束縛と値の型。束縛と変数は wrangler types が wrangler.jsonc と .dev.vars から作る（worker-configuration.d.ts）。
// FCM_SERVICE_ACCOUNT は Android のアプリへ知らせを送るサービスアカウントの鍵（JSON）で、学習者の Firebase のプロジェクトで作る（T023）。
// 無いと知らせは送らない。FCM_BASE は手元の試験（DEV_REPORT=1）だけで使う、FCM の送り先の差し替え。
export type Env = Cloudflare.Env & { FCM_SERVICE_ACCOUNT?: string; FCM_BASE?: string };
