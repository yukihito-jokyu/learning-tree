// adapter 同士の import を止める lint（depguard）があるので、同じパッケージからテストする。
package sqlite

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

const (
	phoneDeviceID        = "11111111-1111-4111-8111-111111111111"
	phoneClientRequestID = "22222222-2222-4222-8222-222222222222"
)

// スマホから頼んだ依頼は origin=phone とスマホの2列を書き、その組で探せる（設計書の「作成キューに入れる依頼を作る」の再送・重複）。
func TestRequestRepository_CreateFromPhone(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)
	addDevice(t, NewDeviceRepository(db), phoneDeviceID, now)

	base := createRootRequest(t, db, "PC から", 1, now)
	phone := createPhoneRootRequest(t, db, base, phoneClientRequestID)

	checkRequestSource(t, db, phone.request.ID(), requestSource{"phone", phoneDeviceID, phoneClientRequestID})
	checkRequestSource(t, db, base.request.ID(), requestSource{origin: "pc"})

	repo := NewRequestRepository(db)

	tests := []struct {
		name            string
		deviceID        string
		clientRequestID string
		wantErr         error
	}{
		{name: "同じスマホと client_request_id の依頼を返す", deviceID: phoneDeviceID, clientRequestID: phoneClientRequestID},
		{
			name: "ほかの client_request_id なら ErrNotFound", deviceID: phoneDeviceID,
			clientRequestID: "33333333-3333-4333-8333-333333333333", wantErr: request.ErrNotFound,
		},
		{
			name: "ほかのスマホなら ErrNotFound", deviceID: "44444444-4444-4444-8444-444444444444",
			clientRequestID: phoneClientRequestID, wantErr: request.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			source, err := request.NewPhoneSource(tt.deviceID, tt.clientRequestID)
			if err != nil {
				t.Fatal(err)
			}

			got, err := repo.FindBySource(t.Context(), source)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindBySource() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr == nil && (got.ID() != phone.request.ID() || got.VideoID() != phone.video.ID()) {
				t.Errorf(
					"FindBySource() = %s %s, want %s %s",
					got.ID(),
					got.VideoID(),
					phone.request.ID(),
					phone.video.ID(),
				)
			}
		})
	}
}

// 同じスマホの同じ client_request_id の依頼は2つ入らない。PC の依頼（どちらも NULL）は重なって入る（data.md の requests の一意キー）。
func TestMigrations_RequestsPhoneUnique(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)
	addDevice(t, NewDeviceRepository(db), phoneDeviceID, now)

	base := createRootRequest(t, db, "PC から", 1, now)
	createRootRequestIn(t, db, base, "PC から2", 2)
	createPhoneRootRequest(t, db, base, phoneClientRequestID)

	source, err := request.NewPhoneSource(phoneDeviceID, phoneClientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	v := createVideo(t, NewVideoRepository(db), base.project.ID(), "二度目", now)

	r, err := request.NewRootCreate(request.RootCreate{
		Project: base.project, Video: v, Template: base.template, Agent: request.AgentClaudeCode, QueuePosition: 9,
		Source: source,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := NewRequestRepository(db).Create(t.Context(), r); err == nil {
		t.Error("同じスマホの同じ client_request_id の依頼が2つ入った")
	}
}

// スマホからの依頼（origin=phone）は device_id が要る（data.md の requests の CHECK）。
func TestMigrations_RequestsPhoneCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		origin   string
		deviceID any
		wantFail bool
	}{
		{name: "PC の依頼は device_id が無くてよい", origin: "pc"},
		{name: "スマホの依頼は device_id があれば入る", origin: "phone", deviceID: phoneDeviceID},
		{name: "スマホの依頼に device_id が無ければ入らない", origin: "phone", wantFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openDB(t, 0)
			migrateApp(t, db)

			// 参照の制約は見ない（PRAGMA foreign_keys を入れていない）ので、親の行は作らない
			const q = `
				INSERT INTO requests (
					id, project_id, kind, origin, agent, instruction, queue_position, created_at, device_id
				)
				VALUES (?, 'p', 'root_create', ?, 'claude_code', 'x', 1, 0, ?)
			`

			_, err := db.ExecContext(t.Context(), q, strings.Repeat("a", 36), tt.origin, tt.deviceID)
			if (err != nil) != tt.wantFail {
				t.Errorf("INSERT error = %v, wantFail %v", err, tt.wantFail)
			}
		})
	}
}

// 前の版の記録に依頼の行があっても、スマホの2列を足す移行が通り、前の行は PC の依頼のまま残る。
func TestMigrations_AddPhoneColumnsToRequests(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)

	if err := Migrate(t.Context(), db, migrationsUpTo(t, 19)); err != nil {
		t.Fatal(err)
	}

	const insertProject = `
		INSERT INTO projects (id, name, folder_path, voice, created_at, updated_at, opened_at)
		VALUES (?, 'p', '/p', 'voicevox:3', 0, 0, 0)
	`

	projectID := strings.Repeat("p", 36)

	execOrFatal(t, db, insertProject, projectID)
	execOrFatal(t, db, `
		INSERT INTO requests (id, project_id, kind, agent, instruction, queue_position, created_at)
		VALUES (?, ?, 'root_create', 'claude_code', 'x', 1, ?)
	`, strings.Repeat("a", 36), projectID, now.UnixMilli())

	migrateApp(t, db)

	var (
		origin                    string
		deviceID, clientRequestID sql.Null[string]
	)

	err := db.QueryRowContext(t.Context(), `SELECT origin, device_id, client_request_id FROM requests`).
		Scan(&origin, &deviceID, &clientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	if origin != "pc" || deviceID.Valid || clientRequestID.Valid {
		t.Errorf("前の行 = %q %v %v", origin, deviceID, clientRequestID)
	}
}

// スマホごとに、そのスマホが作った依頼の created_at の最大を返す。PC の依頼と、依頼の無いスマホは含めない
// （端末の一覧の「最後の依頼」。人が決めた（2026-12-14、#341 の質問で答えた））。
func TestRequestRepository_LastCreatedAtByDevice(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	db := openDBWithForeignKeys(t)
	migrateApp(t, db)

	repo := NewRequestRepository(db)

	empty, err := repo.LastCreatedAtByDevice(t.Context())
	if err != nil || len(empty) != 0 {
		t.Fatalf("依頼が無いときの LastCreatedAtByDevice() = %v, %v, want 空", empty, err)
	}

	// スマホ1は2つ、スマホ2は1つ頼み、スマホ3は頼んでいない
	const otherDeviceID, idleDeviceID = "44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555"

	devices := NewDeviceRepository(db)
	for _, id := range []string{phoneDeviceID, otherDeviceID, idleDeviceID} {
		addDevice(t, devices, id, now)
	}

	base := createRootRequest(t, db, "PC から", 1, now)
	first := createPhoneRootRequest(t, db, base, phoneClientRequestID)
	second := createPhoneRootRequest(t, db, base, "33333333-3333-4333-8333-333333333333")
	other := createPhoneRootRequest(t, db, base, "66666666-6666-4666-8666-666666666666")
	execOrFatal(t, db, `UPDATE requests SET device_id = ? WHERE id = ?`, otherDeviceID, other.request.ID().String())

	// スマホ1は2つめを後に頼んだことにする。スマホ2はスマホ1の最後より前、PC の依頼はどれより後にする
	latest, otherAt := now.Add(time.Hour), now.Add(30*time.Minute)
	setCreatedAt := `UPDATE requests SET created_at = ? WHERE id = ?`
	execOrFatal(t, db, setCreatedAt, now.Add(time.Minute).UnixMilli(), first.request.ID().String())
	execOrFatal(t, db, setCreatedAt, latest.UnixMilli(), second.request.ID().String())
	execOrFatal(t, db, setCreatedAt, otherAt.UnixMilli(), other.request.ID().String())
	execOrFatal(t, db, setCreatedAt, latest.Add(time.Hour).UnixMilli(), base.request.ID().String())

	got, err := repo.LastCreatedAtByDevice(t.Context())
	if err != nil {
		t.Fatalf("LastCreatedAtByDevice() error = %v", err)
	}

	want := map[string]time.Time{phoneDeviceID: latest, otherDeviceID: otherAt}
	if len(got) != len(want) {
		t.Fatalf("LastCreatedAtByDevice() = %v, want %v（頼んでいないスマホ3を含めない）", got, want)
	}

	for id, at := range got {
		if w, ok := want[id.String()]; !ok || !at.Equal(w) {
			t.Errorf("LastCreatedAtByDevice() の %s = %v, want %v", id, at, w)
		}
	}
}

// createPhoneRootRequest は、base のプロジェクトとテンプレートで、phoneDeviceID のスマホから頼んだ元の動画の依頼を足す。
func createPhoneRootRequest(
	t *testing.T,
	db *sql.DB,
	base rootRequestFixture,
	clientRequestID string,
) rootRequestFixture {
	t.Helper()

	source, err := request.NewPhoneSource(phoneDeviceID, clientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	now := base.project.CreatedAt()
	v := createVideo(t, NewVideoRepository(db), base.project.ID(), "スマホから", now)

	r, err := request.NewRootCreate(request.RootCreate{
		Project: base.project, Video: v, Template: base.template, Agent: request.AgentClaudeCode, QueuePosition: 5,
		Source: source,
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := NewRequestRepository(db).Create(t.Context(), r); err != nil {
		t.Fatalf("依頼の Create() error = %v", err)
	}

	return rootRequestFixture{project: base.project, template: base.template, video: v, request: r}
}

// requestSource は、依頼の行の origin・device_id・client_request_id。空の device・client は NULL。
type requestSource struct {
	origin, device, client string
}

// checkRequestSource は、依頼の行の origin・device_id・client_request_id が want であることを確かめる。
func checkRequestSource(t *testing.T, db *sql.DB, id request.ID, want requestSource) {
	t.Helper()

	wantOrigin, wantDevice, wantClient := want.origin, want.device, want.client

	var (
		origin                    string
		deviceID, clientRequestID sql.Null[string]
	)

	err := db.QueryRowContext(t.Context(), `SELECT origin, device_id, client_request_id FROM requests WHERE id = ?`,
		id.String()).Scan(&origin, &deviceID, &clientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	if origin != wantOrigin || deviceID.V != wantDevice || deviceID.Valid != (wantDevice != "") ||
		clientRequestID.V != wantClient || clientRequestID.Valid != (wantClient != "") {
		t.Errorf(
			"依頼の行 = %q %v %v, want %q %q %q",
			origin,
			deviceID,
			clientRequestID,
			wantOrigin,
			wantDevice,
			wantClient,
		)
	}
}
