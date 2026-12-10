package usecase

import (
	"cmp"
	"errors"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

const (
	fixFixtureHTML   = `<main><section data-scene="intro"><h2>はじめに</h2><p>本文 &amp; 例</p></section></main>`
	fixFixtureScript = `{"scenes":[{"id":"intro","lines":["最初の文です。",{"name":"a","text":"次の文です。"}]}]}`
)

func TestVideoUsecase_ListFixContent(t *testing.T) {
	t.Parallel()

	f := newFixFixture(t)

	tests := []struct {
		name      string
		videoID   string
		want      string
		wantState string
		wantErr   error
	}{
		{
			name:    "完了の動画の場面の文字とナレーションの文と内容の版を返す",
			videoID: f.ready.ID().String(),
			want:    "2 intro [text:はじめに text:本文 & 例] [narration:最初の文です。 narration:次の文です。]",
		},
		{name: "ID の形が違えば VIDEO_INVALID_VIDEO_ID", videoID: "x", wantErr: video.ErrInvalidVideoID},
		{name: "無い動画は VIDEO_NOT_FOUND", videoID: video.NewID().String(), wantErr: video.ErrNotFound},
		{name: "削除済みは VIDEO_NOT_FOUND", videoID: f.deleted.ID().String(), wantErr: video.ErrNotFound},
		// IF017 のエラーは INVALID_INPUT・NOT_FOUND だけなので、読むときは作成中も無いとする（PR #220 の見直しの6）
		{name: "作成中は VIDEO_NOT_FOUND", videoID: f.making.ID().String(), wantErr: video.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := f.uc.ListFixContent(t.Context(), ListFixContentVideoInput{VideoID: tt.videoID})

			if tt.wantState != "" {
				checkStateConflict(t, err, tt.wantState)

				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ListFixContent() error = %v, want %v", err, tt.wantErr)
			}

			if err == nil && describeFixContent(got) != tt.want {
				t.Errorf("ListFixContent() = %s, want %s", describeFixContent(got), tt.want)
			}
		})
	}
}

func TestVideoUsecase_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// prepare は、保存の前に記録を変える
		prepare    func(f *fixFixture)
		expected   int64
		edit       func(t *testing.T, f *fixFixture) VideoEditInput
		wantHTML   string
		wantScript string
		wantState  string
		wantErr    error
		wantQueued bool
	}{
		{
			name:     "場面の文字だけなら内容の版を1増やし、依頼は作らない",
			expected: 2,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID:   "intro",
					Target:    "text",
					ElementID: f.elementID(t, "text", 1),
					Value:     "<本文>",
				}
			},
			wantHTML: strings.Replace(fixFixtureHTML, "本文 &amp; 例", "&lt;本文&gt;", 1),
		},
		{
			name:     "ナレーションの文なら同じ保存の中で声の作り直しの依頼を作る",
			expected: 2,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID: "intro", Target: "narration", ElementID: f.elementID(t, "narration", 1),
					Value: "直した文です。",
				}
			},
			wantScript: strings.Replace(fixFixtureScript, "次の文です。", "直した文です。", 1),
			wantQueued: true,
		},
		{
			name: "失敗した依頼は直すのを止めない",
			prepare: func(f *fixFixture) {
				f.requests.requests = []*request.Request{fixRequest(f, request.StateFailed)}
			},
			expected: 2,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID:   "intro",
					Target:    "text",
					ElementID: f.elementID(t, "text", 0),
					Value:     "序",
				}
			},
			wantHTML: strings.Replace(fixFixtureHTML, "はじめに", "序", 1),
		},
		{
			name: "待ちの依頼があれば STATE_CONFLICT",
			prepare: func(f *fixFixture) {
				f.requests.requests = []*request.Request{fixRequest(f, request.StateWaiting)}
			},
			expected: 2,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID:   "intro",
					Target:    "text",
					ElementID: f.elementID(t, "text", 0),
					Value:     "序",
				}
			},
			wantState: "ready",
		},
		{
			name:     "内容の版が違えば REVISION_CONFLICT",
			expected: 1,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID:   "intro",
					Target:    "text",
					ElementID: f.elementID(t, "text", 0),
					Value:     "序",
				}
			},
			wantErr: ErrRevisionConflict,
		},
		{
			name:     "要素のハッシュが今のファイルと違えば REVISION_CONFLICT",
			expected: 2,
			edit: func(*testing.T, *fixFixture) VideoEditInput {
				return VideoEditInput{SceneID: "intro", Target: "text", ElementID: "0:abcdefabcdef", Value: "序"}
			},
			wantErr: ErrRevisionConflict,
		},
		{
			name:     "無い場面は VIDEO_INVALID_EDITS",
			expected: 2,
			edit: func(*testing.T, *fixFixture) VideoEditInput {
				return VideoEditInput{SceneID: "none", Target: "text", ElementID: "0:abcdefabcdef", Value: "序"}
			},
			wantErr: video.ErrInvalidEdits,
		},
		{
			name:     "空白だけの文は VIDEO_INVALID_EDITS",
			expected: 2,
			edit: func(*testing.T, *fixFixture) VideoEditInput {
				return VideoEditInput{SceneID: "intro", Target: "text", ElementID: "0:abcdefabcdef", Value: " "}
			},
			wantErr: video.ErrInvalidEdits,
		},
		{
			name:     "内容の版が0なら VIDEO_INVALID_EXPECTED_CONTENT_REVISION",
			expected: 0,
			edit: func(*testing.T, *fixFixture) VideoEditInput {
				return VideoEditInput{SceneID: "intro", Target: "text", ElementID: "0:abcdefabcdef", Value: "序"}
			},
			wantErr: video.ErrInvalidExpectedContentRevision,
		},
		{
			name:     "記録を確定できなければファイルを元に戻して誤りを返す",
			prepare:  func(f *fixFixture) { f.videos.contentErr = errVideoStore },
			expected: 2,
			edit: func(t *testing.T, f *fixFixture) VideoEditInput {
				t.Helper()

				return VideoEditInput{
					SceneID:   "intro",
					Target:    "text",
					ElementID: f.elementID(t, "text", 0),
					Value:     "序",
				}
			},
			wantErr: errVideoStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			edit := tt.edit(t, f)

			if tt.prepare != nil {
				tt.prepare(f)
			}

			got, err := f.uc.Update(t.Context(), UpdateVideoInput{
				VideoID: f.ready.ID().String(), ExpectedContentRevision: tt.expected, Edits: []VideoEditInput{edit},
			})

			if tt.wantState != "" {
				checkStateConflict(t, err, tt.wantState)
			} else if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}

			checkFixSaved(t, f, got, err, tt.wantQueued)

			wantHTML, wantScript := fixFixtureHTML, fixFixtureScript
			if err == nil {
				wantHTML = cmp.Or(tt.wantHTML, fixFixtureHTML)
				wantScript = cmp.Or(tt.wantScript, fixFixtureScript)
			}

			if f.file("index.html") != wantHTML || f.file("script.json") != wantScript {
				t.Errorf(
					"files = %s / %s, want %s / %s",
					f.file("index.html"),
					f.file("script.json"),
					wantHTML,
					wantScript,
				)
			}
		})
	}
}

// TestVideoUsecase_Update_phone は、スマホからの保存（DeviceID がある）が、境界の検査より先に、設定の既定の作成の AI と
// つながっているかを確かめることを見る（設計書の「スマホの操作を取り次ぐ」の save_fix の AGENT_OFFLINE と検査順）。
func TestVideoUsecase_Update_phone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		agents   fakeAgentStates
		settings map[string]string
		videoID  func(f *fixFixture) string
		wantErr  error
	}{
		{
			name:    "既定の AI とつながっていれば保存する",
			agents:  fakeAgentStates{agentconnection.AgentClaudeCode: false, agentconnection.AgentCodex: true},
			videoID: func(f *fixFixture) string { return f.ready.ID().String() },
		},
		{
			name:    "既定の AI とつながっていなければ AGENT_OFFLINE で、ファイルを変えない",
			agents:  fakeAgentStates{agentconnection.AgentClaudeCode: true, agentconnection.AgentCodex: false},
			videoID: func(f *fixFixture) string { return f.ready.ID().String() },
			wantErr: ErrAgentOffline,
		},
		{
			name:    "AI の接続は動画の ID の形より先に見る",
			agents:  fakeAgentStates{agentconnection.AgentClaudeCode: false, agentconnection.AgentCodex: false},
			videoID: func(*fixFixture) string { return "not-uuid" },
			wantErr: ErrAgentOffline,
		},
		{
			name:     "既定の AI が無ければ Claude Code で確かめる",
			agents:   fakeAgentStates{agentconnection.AgentClaudeCode: true, agentconnection.AgentCodex: false},
			settings: map[string]string{},
			videoID:  func(f *fixFixture) string { return f.ready.ID().String() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			edit := VideoEditInput{SceneID: "intro", Target: "text", ElementID: f.elementID(t, "text", 0), Value: "序"}

			for k := range f.agents {
				delete(f.agents, k)
			}

			maps.Copy(f.agents, tt.agents)

			if tt.settings != nil {
				f.settings.settings = tt.settings
			}

			got, err := f.uc.Update(t.Context(), UpdateVideoInput{
				VideoID: tt.videoID(f), ExpectedContentRevision: 2, Edits: []VideoEditInput{edit}, DeviceID: "phone-1",
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}

			checkPhoneFixSaved(t, f, got, err)
		})
	}
}

func TestVideoUsecase_Recover(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		journal     int64 // 0 は記録のファイルが無い
		voice       bool  // 記録のファイルの、ナレーションを直したか
		wantContent int64
		wantQueued  bool
	}{
		{name: "記録の版が今より大きければ記録の版にする", journal: 3, wantContent: 3},
		{
			// 確定の前に止まったナレーションの直しは、版を上げるのと一緒に声の作り直しの依頼を作る（PR #220 の見直しの3）
			name: "ナレーションの直しで版を上げたら、声の作り直しの依頼も作る", journal: 3, voice: true,
			wantContent: 3, wantQueued: true,
		},
		{name: "記録の版がもう入っていれば版も依頼も変えない", journal: 2, voice: true, wantContent: 2},
		{name: "記録のファイルが無ければ何もしない", wantContent: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixFixture(t)
			if tt.journal > 0 {
				f.files.journals[f.folder()] = FixJournal{ContentRevision: tt.journal, RemakesVoice: tt.voice}
			}

			if err := f.uc.Recover(t.Context()); err != nil {
				t.Fatalf("Recover() error = %v", err)
			}

			checkFixRecovered(t, f, tt.wantContent, tt.wantQueued)
		})
	}
}

// checkPhoneFixSaved は、保存できたなら内容の版が3になって場面の文字が「序」に変わり、断ったならファイルが元のままであることを
// 確かめる。
func checkPhoneFixSaved(t *testing.T, f *fixFixture, got *UpdateVideoOutput, err error) {
	t.Helper()

	want := fixFixtureHTML
	if err == nil {
		want = strings.Replace(fixFixtureHTML, "はじめに", "序", 1)

		if got.ContentRevision != 3 {
			t.Errorf("ContentRevision = %d, want 3", got.ContentRevision)
		}
	}

	if f.file("index.html") != want {
		t.Errorf("index.html = %s, want %s", f.file("index.html"), want)
	}
}

// checkFixRecovered は、起動の回復の後に、内容の版が want になり、記録のファイルが消え、queued なら声の作り直しの依頼が
// 1件だけ作られたことを確かめる。
func checkFixRecovered(t *testing.T, f *fixFixture, want int64, queued bool) {
	t.Helper()

	v, err := f.videos.FindByID(t.Context(), f.ready.ID())
	if err != nil {
		t.Fatal(err)
	}

	if v.ContentRevision() != want || len(f.files.journals) != 0 {
		t.Errorf("content = %d, journals = %v, want %d and none", v.ContentRevision(), f.files.journals, want)
	}

	got := len(f.requests.requests) == 1 && f.requests.requests[0].Kind() == request.KindApplyFix
	if got != queued || len(f.requests.requests) > 1 {
		t.Errorf("requests = %v, want queued %v", f.requests.requests, queued)
	}
}

// checkFixSaved は、保存したら内容の版を1増やして返し、マップの変化を知らせ、ナレーションなら依頼を1件足して処理役を起こし、
// 記録のファイルを消したことを確かめる。断ったら記録を変えず、依頼を足さず、知らせないことを確かめる。
func checkFixSaved(t *testing.T, f *fixFixture, got *UpdateVideoOutput, err error, queued bool) {
	t.Helper()

	v, findErr := f.videos.FindByID(t.Context(), f.ready.ID())
	if findErr != nil {
		t.Fatal(findErr)
	}

	if err != nil {
		if v.ContentRevision() != 2 || len(f.requests.requests) > 1 || len(f.notifier.calls) != 0 ||
			f.waker.count() != 0 {
			t.Errorf(
				"断った後 = 版 %d・依頼 %d・知らせ %v, want 変えない",
				v.ContentRevision(),
				len(f.requests.requests),
				f.notifier.calls,
			)
		}

		return
	}

	if got.ContentRevision != 3 || v.ContentRevision() != 3 || v.Revision() != 4 || len(f.files.journals) != 0 {
		t.Errorf("保存した後 = 返した版 %d・記録の版 %d・版 %d・記録のファイル %v",
			got.ContentRevision, v.ContentRevision(), v.Revision(), f.files.journals)
	}

	if !queued {
		if got.RequestID != "" || f.waker.count() != 0 {
			t.Errorf("文字だけで依頼 %q を作り %d 回起こした", got.RequestID, f.waker.count())
		}

		return
	}

	if len(f.requests.requests) != 1 || f.requests.requests[0].Kind() != request.KindApplyFix ||
		f.requests.requests[0].ID().String() != got.RequestID || f.requests.requests[0].QueuePosition() != 5 ||
		f.waker.count() != 1 {
		t.Errorf("依頼 = %v（返した %q）・起こした %d 回", f.requests.requests, got.RequestID, f.waker.count())
	}
}

// fixRequest は、ready の動画を対象にする state の書き出しの依頼を作る。
func fixRequest(f *fixFixture, state request.State) *request.Request {
	return request.Reconstruct(request.Record{
		ID: request.NewID(), ProjectID: f.project.ID(), VideoID: f.ready.ID(), Kind: request.KindExport,
		Origin: request.OriginPC, Formats: []request.Format{request.FormatMP4}, State: state, QueuePosition: 1,
	})
}

// describeFixContent は、手直しの中身を「版 場面 [種類:文…] [種類:文…]」の文にする。
func describeFixContent(c *VideoFixContentOutput) string {
	var b strings.Builder

	b.WriteString(strconv.FormatInt(c.ContentRevision, 10))

	for _, s := range c.Scenes {
		b.WriteString(
			" " + s.SceneID + " [" + describeFixElements(s.Texts) + "] [" + describeFixElements(s.Narrations) + "]",
		)
	}

	return b.String()
}

func describeFixElements(elements []VideoFixElementOutput) string {
	parts := make([]string, 0, len(elements))

	for _, el := range elements {
		parts = append(parts, el.Kind+":"+el.Value)
	}

	return strings.Join(parts, " ")
}

// fixFixture は、手直しのテストの記録とファイル。ready は内容の版 2 の完了の動画。
type fixFixture struct {
	project  *project.Project
	ready    *video.Video
	making   *video.Video
	deleted  *video.Video
	videos   *fakeVideoRepository
	requests *fakeRequestRepository
	files    *fakeVideoFileClient
	notifier *fakeNotifier
	waker    *fakeQueueWaker
	settings *fakeAppSettingRepository
	agents   fakeAgentStates
	uc       *VideoUsecase
}

func newFixFixture(t *testing.T) *fixFixture {
	t.Helper()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "Go", FolderPath: "/work/go"})
	readyID := video.NewID()
	ready := video.Reconstruct(video.Record{
		ID: readyID, ProjectID: p.ID(), Title: "第1回", FolderName: "videos/" + readyID.String(),
		State: video.StateReady, DurationMs: 60000, ContentRevision: 2, Revision: 3, CreatedAt: now,
	})
	f := &fixFixture{
		project:  p,
		ready:    ready,
		making:   videoFixture(p.ID(), "第2回", video.StateMaking, 0),
		deleted:  videoFixture(p.ID(), "消した", video.StateDeleted, 60000),
		requests: &fakeRequestRepository{maxPosition: 4},
		notifier: &fakeNotifier{},
		waker:    &fakeQueueWaker{},
		settings: &fakeAppSettingRepository{settings: map[string]string{"default_agent": "codex"}},
		agents:   fakeAgentStates{agentconnection.AgentClaudeCode: false, agentconnection.AgentCodex: true},
	}
	f.videos = &fakeVideoRepository{videos: []*video.Video{ready, f.making, f.deleted}}
	f.files = newFakeVideoFileClient(map[string][]byte{
		filepath.Join(f.folder(), "index.html"):  []byte(fixFixtureHTML),
		filepath.Join(f.folder(), "script.json"): []byte(fixFixtureScript),
	})
	f.uc = NewVideoUsecase(
		VideoRecords{
			Videos: f.videos, Deletions: f.videos, Exports: f.requests, Requests: f.requests, Fixes: f.videos,
			Projects: &fakeProjectRepository{projects: []*project.Project{p}},
			Ranges:   &fakeWatchedRangeRepository{},
			Settings: f.settings,
		},
		recordingTxManager{}, f.notifier,
		VideoClients{Folders: &fakeFolderClient{}, Waker: f.waker, Files: f.files, Agents: f.agents},
	)
	f.uc.now = func() time.Time { return now }

	return f
}

func (f *fixFixture) folder() string {
	return filepath.Join(f.project.FolderPath(), filepath.FromSlash(f.ready.FolderName()))
}

func (f *fixFixture) file(name string) string {
	return string(f.files.files[filepath.Join(f.folder(), name)])
}

// elementID は、ready の場面 intro の target の index 番目の要素の ID を返す。
func (f *fixFixture) elementID(t *testing.T, target string, index int) string {
	t.Helper()

	got, err := f.uc.ListFixContent(t.Context(), ListFixContentVideoInput{VideoID: f.ready.ID().String()})
	if err != nil {
		t.Fatalf("ListFixContent() error = %v", err)
	}

	elements := got.Scenes[0].Texts
	if target == "narration" {
		elements = got.Scenes[0].Narrations
	}

	return elements[index].ElementID
}
