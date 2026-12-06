// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

func TestRequestRepository_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	f := createRootRequest(t, db, "行列の固有値", 1, now)

	var (
		kind, origin, state, agent, instruction, params, result string
		videoID, templateID                                     sql.Null[string]
		position, revision, createdAt                           int64
		startedAt, finishedAt                                   sql.Null[int64]
	)

	const q = `
		SELECT video_id, kind, origin, template_id, agent, instruction, params_json, result_json,
			state, queue_position, revision, created_at, started_at, finished_at
		FROM requests WHERE id = ?
	`

	err := db.QueryRowContext(t.Context(), q, f.request.ID().String()).Scan(
		&videoID, &kind, &origin, &templateID, &agent, &instruction, &params, &result,
		&state, &position, &revision, &createdAt, &startedAt, &finishedAt,
	)
	if err != nil {
		t.Fatalf("SELECT error = %v", err)
	}

	if videoID.V != f.video.ID().String() || kind != "root_create" || origin != "pc" ||
		templateID.V != f.template.ID().String() || agent != "claude_code" || instruction != "行列の固有値を3分で" ||
		params != "{}" || result != "{}" || state != "waiting" || position != 1 || revision != 0 ||
		createdAt != now.UnixMilli() || startedAt.Valid || finishedAt.Valid {
		t.Errorf("依頼の行 = %v %q %q %v %q %q %q %q %q %d %d %d %v %v",
			videoID, kind, origin, templateID, agent, instruction, params, result, state, position, revision,
			createdAt, startedAt, finishedAt)
	}

	var (
		title, folderName, videoState string
		parent, term                  sql.Null[string]
		cut, duration                 sql.Null[int64]
		contentRevision, needsCheck   int64
	)

	const vq = `
		SELECT title, folder_name, state, parent_video_id, term, cut_time_ms, duration_ms,
			content_revision, needs_cut_check
		FROM videos WHERE id = ?
	`

	err = db.QueryRowContext(t.Context(), vq, f.video.ID().String()).Scan(
		&title, &folderName, &videoState, &parent, &term, &cut, &duration, &contentRevision, &needsCheck,
	)
	if err != nil {
		t.Fatalf("SELECT error = %v", err)
	}

	if title != "行列の固有値" || folderName != "videos/"+f.video.ID().String() || videoState != "making" ||
		parent.Valid || term.Valid || cut.Valid || duration.Valid || contentRevision != 0 || needsCheck != 0 {
		t.Errorf("動画の行 = %q %q %q %v %v %v %v %d %d",
			title, folderName, videoState, parent, term, cut, duration, contentRevision, needsCheck)
	}
}

func TestRequestRepository_MaxQueuePosition(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		positions []int64
		want      int64
	}{
		{name: "依頼が無ければ 0"},
		{name: "1件なら、その並び", positions: []int64{3}, want: 3},
		{name: "いくつかあれば最大", positions: []int64{2, 9, 4}, want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			for _, pos := range tt.positions {
				createRootRequest(t, db, "題", pos, now)
			}

			got, err := NewRequestRepository(db).MaxQueuePosition(t.Context())
			if err != nil {
				t.Fatalf("MaxQueuePosition() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("MaxQueuePosition() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRequestRepository_ListStatesByProject(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	a := createRootRequest(t, db, "一", 1, now)
	createRootRequestIn(t, db, a, "二", 2)

	failed := createRootRequestIn(t, db, a, "三", 3)
	other := createRootRequest(t, db, "別", 4, now)

	setRequestState(t, db, failed.request.ID(), "failed")
	setRequestState(t, db, other.request.ID(), "running")

	repo := NewRequestRepository(db)

	got, err := repo.ListStatesByProject(t.Context(), a.project.ID())
	if err != nil {
		t.Fatalf("ListStatesByProject() error = %v", err)
	}

	if want := []request.State{request.StateFailed, request.StateWaiting}; !slices.Equal(got, want) {
		t.Errorf("ListStatesByProject() = %v, want %v", got, want)
	}

	none, err := repo.ListStatesByProject(t.Context(), project.NewID())
	if err != nil || len(none) != 0 {
		t.Errorf("依頼の無いプロジェクトの ListStatesByProject() = %v, %v, want 空", none, err)
	}
}

func TestRequestRepository_ListQueue(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	a := createRootRequest(t, db, "一", 3, now)
	b := createRootRequestIn(t, db, a, "二", 1)
	canceled := createRootRequestIn(t, db, a, "取り消した", 2)
	c := createRootRequestIn(t, db, a, "動画を消した", 4)

	setRequestState(t, db, canceled.request.ID(), "canceled")
	execOrFatal(t, db, `UPDATE requests SET state = 'failed', error_summary = ? WHERE id = ?`,
		"声を作れませんでした。", b.request.ID().String())
	execOrFatal(t, db, `UPDATE requests SET video_id = NULL WHERE id = ?`, c.request.ID().String())

	got, err := NewRequestRepository(db).ListQueue(t.Context())
	if err != nil {
		t.Fatalf("ListQueue() error = %v", err)
	}

	type row struct {
		ID, Title, State, ErrorSummary, Instruction string
		Position                                    int64
		Agent                                       request.Agent
		CreatedAt                                   time.Time
	}

	rows := make([]row, 0, len(got))
	for _, q := range got {
		r := q.Request
		rows = append(rows, row{
			ID: r.ID().String(), Title: q.Title, State: string(r.State()), ErrorSummary: r.ErrorSummary(),
			Instruction: r.Instruction(), Position: r.QueuePosition(), Agent: r.Agent(), CreatedAt: r.CreatedAt(),
		})
	}

	instruction := func(title string) string { return title + "を3分で" }
	want := []row{
		{
			ID: b.request.ID().String(), Title: "二", State: "failed", ErrorSummary: "声を作れませんでした。",
			Instruction: instruction("二"), Position: 1, Agent: request.AgentClaudeCode, CreatedAt: now,
		},
		{
			ID: a.request.ID().String(), Title: "一", State: "waiting",
			Instruction: instruction("一"), Position: 3, Agent: request.AgentClaudeCode, CreatedAt: now,
		},
		{
			ID: c.request.ID().String(), State: "waiting",
			Instruction: instruction("動画を消した"), Position: 4, Agent: request.AgentClaudeCode, CreatedAt: now,
		},
	}

	if !slices.Equal(rows, want) {
		t.Errorf("ListQueue() = %+v, want %+v", rows, want)
	}
}

func TestVideoRepository_LatestRootTitleAndCount(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	repo := NewVideoRepository(db)
	p := createProject(t, NewProjectRepository(db), base)

	title, err := repo.LatestRootTitle(t.Context(), p.ID())
	if err != nil || title != "" {
		t.Fatalf("動画の無いプロジェクトの LatestRootTitle() = %q, %v, want 空", title, err)
	}

	first := createVideo(t, repo, p.ID(), "第1回", base)
	second := createVideo(t, repo, p.ID(), "第2回", base.Add(time.Minute))
	deleted := createVideo(t, repo, p.ID(), "消した回", base.Add(2*time.Minute))
	other := createProject(t, NewProjectRepository(db), base)
	createVideo(t, repo, other.ID(), "別の回", base.Add(3*time.Minute))

	execOrFatal(t, db, `UPDATE videos SET state = 'deleted', deleted_at = 1, delete_group_id = 'g' WHERE id = ?`,
		deleted.ID().String())
	execOrFatal(t, db, `UPDATE videos SET state = 'ready', duration_ms = 1000 WHERE id = ?`, first.ID().String())
	execOrFatal(t, db, `
		INSERT INTO videos (
			id, project_id, parent_video_id, cut_time_ms, term, title, folder_name, created_at, updated_at
		)
		VALUES (?, ?, ?, 0, '用語', '派生', 'videos/x', ?, ?)`,
		video.NewID().String(), p.ID().String(), first.ID().String(), base.Add(time.Hour).UnixMilli(),
		base.Add(time.Hour).UnixMilli())

	title, err = repo.LatestRootTitle(t.Context(), p.ID())
	if err != nil || title != second.Title() {
		t.Errorf("LatestRootTitle() = %q, %v, want 削除していない最後の元の動画の %q", title, err, second.Title())
	}

	roots, derived, err := repo.CountByProject(t.Context(), p.ID())
	if err != nil || roots != 2 || derived != 1 {
		t.Errorf("CountByProject() = %d, %d, %v, want 削除していない元の動画 2 と派生 1", roots, derived, err)
	}
}

func TestMigrations_RequestsReferences(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		delete        func(t *testing.T, db *sql.DB, f rootRequestFixture)
		wantRequest   bool // 依頼の行が残る
		wantVideo     bool // 動画の行が残る
		wantTemplate  bool // 依頼の template_id が残る
		wantVideoLink bool // 依頼の video_id が残る
	}{
		{
			name: "テンプレートを消すと、依頼は残り template_id が NULL になる",
			delete: func(t *testing.T, db *sql.DB, f rootRequestFixture) {
				t.Helper()
				execOrFatal(t, db, `DELETE FROM templates WHERE id = ?`, f.template.ID().String())
			},
			wantRequest: true, wantVideo: true, wantVideoLink: true,
		},
		{
			name: "動画の行を消すと、依頼は残り video_id が NULL になる",
			delete: func(t *testing.T, db *sql.DB, f rootRequestFixture) {
				t.Helper()
				execOrFatal(t, db, `DELETE FROM videos WHERE id = ?`, f.video.ID().String())
			},
			wantRequest: true, wantTemplate: true,
		},
		{
			name: "プロジェクトを消すと、動画と依頼の行も一緒に消える",
			delete: func(t *testing.T, db *sql.DB, f rootRequestFixture) {
				t.Helper()
				execOrFatal(t, db, `DELETE FROM projects WHERE id = ?`, f.project.ID().String())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			// 外部キーの検査は接続ごとの設定なので、接続を1つにしてから有効にする（アプリは infra/database で有効にする）
			db.SetMaxOpenConns(1)
			execOrFatal(t, db, "PRAGMA foreign_keys = ON")
			migrateApp(t, db)

			f := createRootRequest(t, db, "題", 1, now)
			tt.delete(t, db, f)

			var templateID, videoID sql.Null[string]

			err := db.QueryRowContext(t.Context(), `SELECT template_id, video_id FROM requests WHERE id = ?`,
				f.request.ID().String()).Scan(&templateID, &videoID)
			if gotRequest := err == nil; gotRequest != tt.wantRequest {
				t.Fatalf("依頼の行が残った = %v (%v), want %v", gotRequest, err, tt.wantRequest)
			}

			if tt.wantRequest && (templateID.Valid != tt.wantTemplate || videoID.Valid != tt.wantVideoLink) {
				t.Errorf(
					"template_id = %v, video_id = %v, want 残る %v・%v",
					templateID,
					videoID,
					tt.wantTemplate,
					tt.wantVideoLink,
				)
			}

			var n int

			row := db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM videos WHERE id = ?`, f.video.ID().String())
			if err := row.Scan(&n); err != nil {
				t.Fatal(err)
			}

			if (n == 1) != tt.wantVideo {
				t.Errorf("動画の行が残った = %v, want %v", n == 1, tt.wantVideo)
			}
		})
	}
}

func TestMigrations_RequestsAndVideosCheck(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC).UnixMilli()

	tests := []struct {
		name     string
		q        string
		wantFail bool
	}{
		{
			name: "元の動画の作成は AI と指示文があれば入る",
			q: `INSERT INTO requests (id, project_id, kind, agent, instruction, queue_position, created_at)
				VALUES (:rid, :pid, 'root_create', 'codex', '文', 1, :now)`,
		},
		{
			name: "元の動画の作成で AI が無ければ入らない",
			q: `INSERT INTO requests (id, project_id, kind, instruction, queue_position, created_at)
				VALUES (:rid, :pid, 'root_create', '文', 1, :now)`,
			wantFail: true,
		},
		{
			name: "元の動画の作成で指示文が無ければ入らない",
			q: `INSERT INTO requests (id, project_id, kind, agent, queue_position, created_at)
				VALUES (:rid, :pid, 'root_create', 'codex', 1, :now)`,
			wantFail: true,
		},
		{
			name: "書き出しは AI と指示文が無くても入る",
			q: `INSERT INTO requests (id, project_id, kind, queue_position, created_at)
				VALUES (:rid, :pid, 'export', 1, :now)`,
		},
		{
			name: "書き出しに AI を付けると入らない",
			q: `INSERT INTO requests (id, project_id, kind, agent, instruction, queue_position, created_at)
				VALUES (:rid, :pid, 'export', 'codex', '文', 1, :now)`,
			wantFail: true,
		},
		{
			name: "決まった種類にない kind は入らない",
			q: `INSERT INTO requests (id, project_id, kind, queue_position, created_at)
				VALUES (:rid, :pid, 'root', 1, :now)`,
			wantFail: true,
		},
		{
			name: "決まった AI にない agent は入らない",
			q: `INSERT INTO requests (id, project_id, kind, agent, instruction, queue_position, created_at)
				VALUES (:rid, :pid, 'root_create', 'gpt', '文', 1, :now)`,
			wantFail: true,
		},
		{
			name: "決まった状態にない state は入らない",
			q: `INSERT INTO requests (id, project_id, kind, state, queue_position, created_at)
				VALUES (:rid, :pid, 'export', 'paused', 1, :now)`,
			wantFail: true,
		},
		{
			name: "題がちょうど100文字の動画は入る",
			q: `INSERT INTO videos (id, project_id, title, folder_name, created_at, updated_at)
				VALUES (:rid, :pid, printf('%.100c', 'a'), 'videos/x', :now, :now)`,
		},
		{
			name: "題が101文字の動画は入らない",
			q: `INSERT INTO videos (id, project_id, title, folder_name, created_at, updated_at)
				VALUES (:rid, :pid, printf('%.101c', 'a'), 'videos/x', :now, :now)`,
			wantFail: true,
		},
		{
			name: "題が空の動画は入らない",
			q: `INSERT INTO videos (id, project_id, title, folder_name, created_at, updated_at)
				VALUES (:rid, :pid, '', 'videos/x', :now, :now)`,
			wantFail: true,
		},
		{
			name: "切り出し元が無いのに用語だけある動画は入らない",
			q: `INSERT INTO videos (id, project_id, term, title, folder_name, created_at, updated_at)
				VALUES (:rid, :pid, '用語', '題', 'videos/x', :now, :now)`,
			wantFail: true,
		},
		{
			name: "削除の時刻が無いのに削除済みの動画は入らない",
			q: `INSERT INTO videos (id, project_id, title, folder_name, state, created_at, updated_at)
				VALUES (:rid, :pid, '題', 'videos/x', 'deleted', :now, :now)`,
			wantFail: true,
		},
		{
			name: "長さが無いのに完了の動画は入らない",
			q: `INSERT INTO videos (id, project_id, title, folder_name, state, created_at, updated_at)
				VALUES (:rid, :pid, '題', 'videos/x', 'ready', :now, :now)`,
			wantFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			p := createProject(t, NewProjectRepository(db), time.UnixMilli(now).UTC())

			_, err := db.ExecContext(t.Context(), tt.q,
				sql.Named("rid", request.NewID().String()), sql.Named("pid", p.ID().String()), sql.Named("now", now))
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

// rootRequestFixture は、記録に足した元の動画の作成の依頼と、その動画・プロジェクト・テンプレート。
type rootRequestFixture struct {
	project  *project.Project
	template *template.Template
	video    *video.Video
	request  *request.Request
}

// createRootRequest は、新しいプロジェクトと保存済みの元の動画用のテンプレートを足し、その上に依頼を足す。
func createRootRequest(t *testing.T, db *sql.DB, title string, position int64, now time.Time) rootRequestFixture {
	t.Helper()

	p := createProject(t, NewProjectRepository(db), now)

	tp := template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: template.KindRoot, Name: "回", LengthLabel: "3分",
		Body: "{動画の題}を{長さ}で{解説する内容}", State: template.StateSaved, CreatedAt: now, UpdatedAt: now,
	})
	if err := NewTemplateRepository(db).Create(t.Context(), tp); err != nil {
		t.Fatalf("テンプレートの Create() error = %v", err)
	}

	return createRootRequestIn(t, db, rootRequestFixture{project: p, template: tp}, title, position)
}

// createRootRequestIn は、base のプロジェクトの中に、作成中の元の動画と、base のテンプレートを使った待ちの依頼を足す。
// 時刻はプロジェクトを作った時刻にする。
func createRootRequestIn(
	t *testing.T, db *sql.DB, base rootRequestFixture, title string, position int64,
) rootRequestFixture {
	t.Helper()

	p, tp, now := base.project, base.template, base.project.CreatedAt()
	v := createVideo(t, NewVideoRepository(db), p.ID(), title, now)

	r, err := request.NewRootCreate(request.RootCreate{
		Project: p, Video: v, Template: tp, Agent: request.AgentClaudeCode, QueuePosition: position,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := NewRequestRepository(db).Create(t.Context(), r); err != nil {
		t.Fatalf("依頼の Create() error = %v", err)
	}

	return rootRequestFixture{project: p, template: tp, video: v, request: r}
}

// createVideo は、プロジェクトの中に作成中の元の動画を足す。
func createVideo(t *testing.T, repo *VideoRepository, projectID project.ID, title string, now time.Time) *video.Video {
	t.Helper()

	v, err := video.NewRoot(projectID, title, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(t.Context(), v); err != nil {
		t.Fatalf("動画の Create() error = %v", err)
	}

	return v
}

// setRequestState は、依頼の行の状態だけを書き換える（ほかの状態は、それを作る issue の処理で変わる）。
func setRequestState(t *testing.T, db *sql.DB, id request.ID, state string) {
	t.Helper()

	execOrFatal(t, db, `UPDATE requests SET state = ? WHERE id = ?`, state, id.String())
}

// execOrFatal は、q を流し、失敗したらテストを止める。
func execOrFatal(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()

	if _, err := db.ExecContext(t.Context(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}
