package usecase

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// 声の作り直しの写しが残っている動画は、画面での保存を断る。保存を通すと、次の起動で写しに戻り、直した文が消えるため
// （PR #220 の見直しの1）。
func TestVideoUsecase_Update_leftBackup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		state  request.State
		backup bool
		// wantState は STATE_CONFLICT の今の状態。空なら保存できる。写しが残るときは、進行中の依頼で断るときと画面の文を
		// 分けるため、写しの依頼の状態を返す（PR #220 の2回目の見直しの2）
		wantState string
	}{
		{name: "失敗した反映の写しが残っていれば STATE_CONFLICT", state: request.StateFailed, backup: true, wantState: "failed"},
		{name: "取り消した反映の写しが残っていれば STATE_CONFLICT", state: request.StateCanceled, backup: true, wantState: "canceled"},
		{name: "完了した反映の写しは、戻さずに消すだけなので止めない", state: request.StateDone, backup: true},
		{name: "写しが無い失敗の反映は止めない", state: request.StateFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			r := request.Reconstruct(request.Record{
				ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindApplyFix,
				Origin: request.OriginPC, State: tt.state, QueuePosition: 1,
			})
			f.requests.requests = []*request.Request{r}

			if tt.backup {
				f.files.backups[r.BackupPath(f.project.FolderPath())] = map[string][]byte{
					filepath.Join(f.folder(), "index.html"): []byte(fixFixtureHTML),
				}
			}

			_, err := f.uc.Update(t.Context(), fixTextEdit(t, f, "序"))

			if tt.wantState == "" {
				if err != nil {
					t.Fatalf("Update() error = %v", err)
				}

				return
			}

			checkStateConflict(t, err, tt.wantState)

			if f.file("index.html") != fixFixtureHTML {
				t.Errorf("index.html = %s, want 変えない", f.file("index.html"))
			}
		})
	}
}

// ファイルを置き換えている間に進行中の依頼が入ったら、確定のトランザクションの中で見つけて断り、ファイルを元に戻す
// （IF037 の許可状態。PR #220 の見直しの4）。
func TestVideoUsecase_Update_openRequestDuringWrite(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state request.State
	}{
		{name: "待ちの依頼が入ったら STATE_CONFLICT", state: request.StateWaiting},
		{name: "作成中の依頼が入ったら STATE_CONFLICT", state: request.StateRunning},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			in := fixTextEdit(t, f, "序")
			f.files.writeHook = func() {
				f.files.writeHook = nil
				f.requests.requests = []*request.Request{fixRequest(f, tt.state)}
			}

			_, err := f.uc.Update(t.Context(), in)

			checkStateConflict(t, err, "ready")

			v, findErr := f.videos.FindByID(t.Context(), f.ready.ID())
			if findErr != nil {
				t.Fatal(findErr)
			}

			if f.file("index.html") != fixFixtureHTML || v.ContentRevision() != 2 {
				t.Errorf("断った後 = %s・版 %d, want 元のファイルと版 2", f.file("index.html"), v.ContentRevision())
			}
		})
	}
}

// 記録を確定した後に記録のファイルを消せなくても、保存はできたので成功を返し、知らせて処理役を起こす。残った記録のファイルは
// 起動の回復で消える（PR #220 の見直しの5）。
func TestVideoUsecase_Update_finishFailsAfterCommit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		narration bool
		wantWakes int
	}{
		{name: "文字だけなら成功を返してマップの変化を知らせる"},
		{name: "ナレーションなら依頼を返して処理役を起こす", narration: true, wantWakes: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			in := fixTextEdit(t, f, "序")

			if tt.narration {
				in = fixNarrationEdit(t, f, "直した文です。")
			}

			f.files.finishErr = errFake

			got, err := f.uc.Update(t.Context(), in)
			if err != nil {
				t.Fatalf("Update() error = %v, want nil", err)
			}

			if got.ContentRevision != 3 || (got.RequestID != "") != tt.narration || f.waker.count() != tt.wantWakes ||
				!strings.Contains(strings.Join(f.notifier.calls, " "), "map_changed:") {
				t.Errorf("Update() = %+v・知らせ %v・起こした %d 回", got, f.notifier.calls, f.waker.count())
			}
		})
	}
}

// fixTextEdit は、ready の場面 intro の最初の文字を value に直す入力を返す。
func fixTextEdit(t *testing.T, f *fixFixture, value string) UpdateVideoInput {
	t.Helper()

	return UpdateVideoInput{
		VideoID: f.ready.ID().String(), ExpectedContentRevision: 2,
		Edits: []VideoEditInput{{SceneID: "intro", Target: "text", ElementID: f.elementID(t, "text", 0), Value: value}},
	}
}

// fixNarrationEdit は、ready の場面 intro の2つめのナレーションの文を value に直す入力を返す。
func fixNarrationEdit(t *testing.T, f *fixFixture, value string) UpdateVideoInput {
	t.Helper()

	return UpdateVideoInput{
		VideoID: f.ready.ID().String(), ExpectedContentRevision: 2,
		Edits: []VideoEditInput{{
			SceneID: "intro", Target: "narration", ElementID: f.elementID(t, "narration", 1), Value: value,
		}},
	}
}
