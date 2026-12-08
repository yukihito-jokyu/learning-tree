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
