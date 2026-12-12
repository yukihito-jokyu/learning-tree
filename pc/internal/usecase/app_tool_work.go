package usecase

import "sync"

// AppToolWork は、1つの依頼のセッションでアプリの道具が中核で続けている作業（voice_speak・deck_voice の合成）を数える。
// 作成の処理役は、依頼の実行が終わったら、写しで戻すか作りかけのフォルダを消す前に Close で締め切り、続いている作業が
// 止まりきるまで待つ（止めた作業が、戻した動画のフォルダへ書き続けないように）。締め切った後は Start が false を返す。
type AppToolWork struct {
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

// Start は、作業を1つ数える。締め切った後なら数えずに false を返す（呼び手は作業を始めない）。true なら、作業が
// 止まりきったら End を呼ぶ。
func (w *AppToolWork) Start() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return false
	}

	w.wg.Add(1)

	return true
}

// End は、Start で数えた作業が止まりきったことを伝える。
func (w *AppToolWork) End() {
	w.wg.Done()
}

// Close は、新しい作業を締め切り、数えている作業がすべて End を呼ぶまで待つ。
func (w *AppToolWork) Close() {
	w.mu.Lock()
	w.closed = true
	w.mu.Unlock()

	w.wg.Wait()
}

// AppToolVoice は、1つの依頼のセッションで、声を作れないまま（local-tts を使えない TTS_NOT_READY のまま）かを持つ。
// 声の道具が TTS_NOT_READY を返すと立ち、deck_voice で声を作れると下りる。deck_voice で声を作れた後は、deck_voice の
// TTS_NOT_READY だけで立ち直す（ほかの声の道具が使えなくても、作った声は動画に残るので）。作成の処理役は、作成の AI が
// 作り終えたときに立っていれば、声の無い動画を完了にせず、依頼を失敗にする（人が決めた（2026-12-12、#311））。
// nil なら何もしない。
type AppToolVoice struct {
	mu      sync.Mutex
	unready bool
	voiced  bool
}

// Unready は、声を作れないまま（TTS_NOT_READY のまま）かを返す。
func (v *AppToolVoice) Unready() bool {
	if v == nil {
		return false
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	return v.unready
}

// markUnready は、声の道具が TTS_NOT_READY を返したことを残す。deck_voice で声を作れた後なら残さない。
func (v *AppToolVoice) markUnready() {
	if v == nil {
		return
	}

	v.mu.Lock()
	v.unready = v.unready || !v.voiced
	v.mu.Unlock()
}

// markDeckUnready は、deck_voice が TTS_NOT_READY で声を作れなかったことを残す（前に作れていても立ち直す）。
func (v *AppToolVoice) markDeckUnready() {
	if v == nil {
		return
	}

	v.mu.Lock()
	v.unready, v.voiced = true, false
	v.mu.Unlock()
}

// markVoiced は、deck_voice で声を作れたことを残す。
func (v *AppToolVoice) markVoiced() {
	if v == nil {
		return
	}

	v.mu.Lock()
	v.unready, v.voiced = false, true
	v.mu.Unlock()
}
