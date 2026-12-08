// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// 書き出しの依頼を足し、取り出して完了にするまで、形式と書き出したファイルの場所を params_json と result_json に書いて読み戻す。
// 作成の AI・テンプレート・指示文は NULL にする（data.md の requests の CHECK）。
func TestRequestRepository_export(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	v := readyVideo(t, db, now)
	repo := NewRequestRepository(db)
	// 両方の形式を、選んだ順のまま書いて読む（設計書の確認 C014 の「result_jsonに2つのファイルの場所があり」）
	formats := []request.Format{request.FormatMP4, request.FormatPPTX}
	outputs := []string{"/work/p/videos/v/out/v.mp4", "/work/p/videos/v/out/v.pptx"}

	r, err := request.NewExport(
		request.Export{Video: v, Formats: formats, QueuePosition: 2},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err = repo.Create(t.Context(), r); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	checkExportRow(t, db, r.ID(), `{"formats":["mp4","pptx"]}`, "{}")

	got, err := repo.FindByID(t.Context(), r.ID())
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if !slices.Equal(got.Formats(), formats) || got.Kind() != request.KindExport ||
		got.Agent() != "" || got.Instruction() != "" || got.TemplateID() != "" || got.Outputs() != nil {
		t.Errorf(
			"読んだ依頼 = %s %v %q %q %q %v",
			got.Kind(),
			got.Formats(),
			got.Agent(),
			got.Instruction(),
			got.TemplateID(),
			got.Outputs(),
		)
	}

	if err = got.Start(now); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), got); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	if err = got.CompleteExport(outputs, now); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateState(t.Context(), got); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}

	checkExportRow(
		t,
		db,
		r.ID(),
		`{"formats":["mp4","pptx"]}`,
		`{"outputs":["/work/p/videos/v/out/v.mp4","/work/p/videos/v/out/v.pptx"]}`,
	)

	queued, err := repo.ListByState(t.Context(), request.StateDone)
	if err != nil {
		t.Fatalf("ListByState() error = %v", err)
	}

	if len(queued) != 1 || !slices.Equal(queued[0].Outputs(), outputs) {
		t.Errorf("完了の依頼 = %d 件 %v", len(queued), queued)
	}
}

func TestVideoRepository_UpdateMP4Revision(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		// fixed は、書き出す前に手直しで上がった内容の版。0 なら手直しをしない
		fixed int64
		want  int64
	}{
		{name: "完了の直後に書き出すと、完了時の内容の版 1 を写す", want: 1},
		{name: "手直しで上がった内容の版を写す", fixed: 2, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			repo := NewVideoRepository(db)
			v := readyVideo(t, db, now)

			if tt.fixed != 0 {
				execOrFatal(t, db, `UPDATE videos SET content_revision = ? WHERE id = ?`, tt.fixed, v.ID().String())
			}

			saved := exportMP4(t, repo, v.ID(), tt.want)

			rev, ok := saved.MP4Revision()
			if fmt.Sprint(rev, ok, saved.Revision()) != fmt.Sprint(tt.want, true, v.Revision()) {
				t.Errorf("書き出した後の動画 = MP4 の版 %d %v・版 %d, want %d true・版 %d（版は上げない）",
					rev, ok, saved.Revision(), tt.want, v.Revision())
			}
		})
	}
}

func TestVideoRepository_UpdateMP4Revision_notReady(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	v := readyVideo(t, db, now)

	making := createVideo(t, repo, v.ProjectID(), "作成中", now)
	if err := repo.UpdateMP4Revision(t.Context(), making); !errors.Is(err, video.ErrNotFound) {
		t.Errorf("作成中の UpdateMP4Revision() error = %v, want ErrNotFound", err)
	}
}

// exportMP4 は、保存した動画を読み、内容の版が wantContent でまだ書き出していないことを確かめてから、
// MP4 を書き出した版を書き、読み直して返す。
func exportMP4(t *testing.T, repo *VideoRepository, id video.ID, wantContent int64) *video.Video {
	t.Helper()

	got, err := repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := got.MP4Revision(); ok || got.ContentRevision() != wantContent {
		t.Fatalf("書き出す前の動画 = 内容の版 %d、MP4 の版あり %v, want %d・なし", got.ContentRevision(), ok, wantContent)
	}

	if err = got.MarkMP4Exported(); err != nil {
		t.Fatal(err)
	}

	if err = repo.UpdateMP4Revision(t.Context(), got); err != nil {
		t.Fatalf("UpdateMP4Revision() error = %v", err)
	}

	saved, err := repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return saved
}

// readyVideo は、プロジェクトの中に完了の元の動画を足して返す。
func readyVideo(t *testing.T, db *sql.DB, now time.Time) *video.Video {
	t.Helper()

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), now)
	v := createVideo(t, repo, p.ID(), "行列", now)

	if err := v.MarkReady(183000, now); err != nil {
		t.Fatal(err)
	}

	if err := repo.MarkReady(t.Context(), v); err != nil {
		t.Fatalf("MarkReady() error = %v", err)
	}

	return v
}

// checkExportRow は、依頼の行の params_json・result_json と、作成の AI・テンプレート・指示文が NULL かを確かめる。
func checkExportRow(t *testing.T, db *sql.DB, id request.ID, wantParams, wantResult string) {
	t.Helper()

	var (
		params, result                 string
		agent, templateID, instruction sql.Null[string]
	)

	const q = `SELECT params_json, result_json, agent, template_id, instruction FROM requests WHERE id = ?`

	err := db.QueryRowContext(t.Context(), q, id.String()).Scan(&params, &result, &agent, &templateID, &instruction)
	if err != nil {
		t.Fatalf("SELECT error = %v", err)
	}

	if params != wantParams || result != wantResult || agent.Valid || templateID.Valid || instruction.Valid {
		t.Errorf(
			"依頼の行 = %s %s %v %v %v, want %s %s と NULL",
			params,
			result,
			agent,
			templateID,
			instruction,
			wantParams,
			wantResult,
		)
	}
}
