package device

// NotifyState は、設定の「お知らせ」の区画に示す知らせの状態（ui.md の「スマホアプリ キューと設定」の「受け取る・準備中・受けない」）。
type NotifyState string

// 知らせの状態。
const (
	// NotifyOn は「受け取る」。今のトークンと今のスイッチの値を取り次ぎ役に置けた。
	NotifyOn NotifyState = "on"
	// NotifyPreparing は「準備中」。受けられる端末だが、今のトークンと今のスイッチの値をまだ取り次ぎ役に置けていない。
	NotifyPreparing NotifyState = "preparing"
	// NotifyOff は「受けない」。
	NotifyOff NotifyState = "off"
)

// NotifyReason は、受けない・準備中のときに区画に添える理由。受け取るときは空。
type NotifyReason string

// 知らせの状態の理由。
const (
	NotifyReasonNone NotifyReason = ""
	// NotifyReasonDisabled は、スイッチがオフ。
	NotifyReasonDisabled NotifyReason = "disabled"
	// NotifyReasonNotPermitted は、Android の知らせの許可が無いか、チャンネル creation_high を切った。
	NotifyReasonNotPermitted NotifyReason = "not_permitted"
	// NotifyReasonNoDestination は、FCM のトークン（宛先）を取れない（Google Play の開発者サービスが無いなど）。
	NotifyReasonNoDestination NotifyReason = "no_destination"
	// NotifyReasonNotPaired は、PC とつないでいない。
	NotifyReasonNotPaired NotifyReason = "not_paired"
	// NotifyReasonWaitingDestination は、FCM のトークンをまだ受けていない。
	NotifyReasonWaitingDestination NotifyReason = "waiting_destination"
	// NotifyReasonNotSent は、トークンはあるが、今の値を取り次ぎ役にまだ置けていない（送れなかった、送っている途中）。
	NotifyReasonNotSent NotifyReason = "not_sent"
)

// NotifyFacts は、知らせの状態を決めるのに使う、今わかっていること。
type NotifyFacts struct {
	// Enabled は、スイッチ「できたら知らせる」の値（phone_storage の notify_enabled）。
	Enabled bool
	// PermissionKnown は、Android の Java から許可の有無を受けたか。受けていなければ許可とトークンの失敗では止めない。
	PermissionKnown bool
	// Permitted は、Android の知らせの許可があり、チャンネル creation_high を切っていないか。
	Permitted bool
	// TokenFailed は、この起動で FCM のトークンを取れなかったか。
	TokenFailed bool
	// Paired は、PC とつないであるか。
	Paired bool
	// LatestToken は、この起動で FCM から受けた最新のトークン（無ければ空）。
	LatestToken string
	// RegisteredToken は、今のスイッチの値で取り次ぎ役に置けたトークン（phone_storage の push_token。無ければ空）。
	RegisteredToken string
}

// JudgeNotify は、知らせの状態と理由を決める。上から順に、オフ・許可が無い・宛先を取れない・つないでいない
// なら受けない、今の宛先と値を取り次ぎ役に置けていなければ準備中、置けたら受け取る（#293 の完了条件。人が決めた
// （2026-12-12、#293 の質問で答えた））。オフでも、つないであり、この起動で受けた宛先をオフの値で取り次ぎ役に
// 置けていなければ、取り次ぎ役はまだ知らせを送るので準備中にする（送れなかったら準備中、も人が決めた）。
func JudgeNotify(f NotifyFacts) (NotifyState, NotifyReason) {
	switch {
	case !f.Enabled && f.Paired && f.LatestToken != "" && f.RegisteredToken != f.LatestToken:
		return NotifyPreparing, NotifyReasonNotSent
	case !f.Enabled:
		return NotifyOff, NotifyReasonDisabled
	case f.PermissionKnown && !f.Permitted:
		return NotifyOff, NotifyReasonNotPermitted
	case f.PermissionKnown && f.TokenFailed:
		return NotifyOff, NotifyReasonNoDestination
	case !f.Paired:
		return NotifyOff, NotifyReasonNotPaired
	case f.LatestToken == "":
		return NotifyPreparing, NotifyReasonWaitingDestination
	case f.RegisteredToken != f.LatestToken:
		return NotifyPreparing, NotifyReasonNotSent
	default:
		return NotifyOn, NotifyReasonNone
	}
}
