package sqlite

import (
	"database/sql"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequestRepository_Model(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		model   string
		wantRow sql.Null[string]
	}{
		{name: "モデルを選んだ依頼は、その値を書いて読む", model: "haiku", wantRow: sql.Null[string]{V: "haiku", Valid: true}},
		{name: "モデルを指定しない依頼は NULL を書き、空で読む", model: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, r := createModelRequest(t, tt.model)

			var row sql.Null[string]

			err := db.QueryRowContext(t.Context(), `SELECT model FROM requests WHERE id = ?`, r.ID().String()).
				Scan(&row)
			if err != nil {
				t.Fatal(err)
			}

			if row != tt.wantRow {
				t.Errorf("model の列 = %v, want %v", row, tt.wantRow)
			}

			if got := readModels(t, NewRequestRepository(db), r.ID()); got != [3]string{tt.model, tt.model, tt.model} {
				t.Errorf("FindByID・ListQueue・ListByState のモデル = %q, want どれも %q", got, tt.model)
			}
		})
	}
}

// createModelRequest は、モデルが model の待ちの依頼を作って保存する。
func createModelRequest(t *testing.T, model string) (*sql.DB, *request.Request) {
	t.Helper()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDB(t, 0)
	migrateApp(t, db)

	base := createRootRequest(t, db, "行列の積", 1, now)
	v := createVideo(t, NewVideoRepository(db), base.project.ID(), "行列の固有値", now)

	r, err := request.NewRootCreate(request.RootCreate{
		Project: base.project, Video: v, Template: base.template, Agent: request.AgentClaudeCode,
		Model: model, QueuePosition: 2,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := NewRequestRepository(db).Create(t.Context(), r); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return db, r
}

// readModels は、id の依頼のモデルを、FindByID・ListQueue・ListByState（待ち）の順に読む。無ければ "-" にする。
func readModels(t *testing.T, repo *RequestRepository, id request.ID) [3]string {
	t.Helper()

	got := [3]string{"-", "-", "-"}

	found, err := repo.FindByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	got[0] = found.Model()

	queued, err := repo.ListQueue(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	for _, q := range queued {
		if q.Request.ID() == id {
			got[1] = q.Request.Model()
		}
	}

	waiting, err := repo.ListByState(t.Context(), request.StateWaiting)
	if err != nil {
		t.Fatal(err)
	}

	for _, w := range waiting {
		if w.ID() == id {
			got[2] = w.Model()
		}
	}

	return got
}
