package request_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

const (
	testDeviceID        = "11111111-1111-4111-8111-111111111111"
	testClientRequestID = "22222222-2222-4222-8222-222222222222"
)

func TestNewPhoneSource(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		deviceID        string
		clientRequestID string
		wantClient      string
		wantErr         error
	}{
		{
			name:            "スマホの ID とスマホが作った UUID を持つ",
			deviceID:        testDeviceID,
			clientRequestID: testClientRequestID,
			wantClient:      testClientRequestID,
		},
		{
			name:            "大文字の UUID は小文字にそろえる",
			deviceID:        testDeviceID,
			clientRequestID: "AAAAAAAA-BBBB-4CCC-8DDD-EEEEEEEEEEEE",
			wantClient:      "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		},
		{
			name:            "client_request_id が UUID でなければ ErrInvalidClientRequestID",
			deviceID:        testDeviceID,
			clientRequestID: "x",
			wantErr:         request.ErrInvalidClientRequestID,
		},
		{
			name:     "client_request_id が空なら ErrInvalidClientRequestID",
			deviceID: testDeviceID,
			wantErr:  request.ErrInvalidClientRequestID,
		},
		{
			name:            "スマホの ID が UUID の版4でなければ ErrInvalidDeviceID",
			deviceID:        "x",
			clientRequestID: testClientRequestID,
			wantErr:         device.ErrInvalidDeviceID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.NewPhoneSource(tt.deviceID, tt.clientRequestID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPhoneSource() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got.Origin() != request.OriginPhone || got.DeviceID().String() != testDeviceID ||
				got.ClientRequestID() != tt.wantClient {
				t.Errorf("NewPhoneSource() = %+v", got)
			}
		})
	}
}

// 頼み手のゼロの値は PC の画面で、作った依頼は origin=pc になる。スマホの頼み手なら origin=phone とスマホの2つの値を持つ。
func TestNewRootCreate_Source(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	p := project.Reconstruct(project.Record{
		ID: project.NewID(), Name: "線形代数", FolderPath: "/p", Voice: "voicevox:3",
		CreatedAt: now, UpdatedAt: now, OpenedAt: now,
	})
	tpl := template.Reconstruct(template.Record{
		ID: template.NewID(), Kind: template.KindRoot, Name: "回", LengthLabel: "3分", Body: "{動画の題}",
		State: template.StateSaved, Revision: 1, CreatedAt: now, UpdatedAt: now,
	})

	phone, err := request.NewPhoneSource(testDeviceID, testClientRequestID)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		source     request.Source
		wantOrigin request.Origin
		wantDevice string
		wantClient string
	}{
		{name: "頼み手が無ければ PC の画面から", wantOrigin: request.OriginPC},
		{
			name: "スマホの頼み手ならスマホから", source: phone,
			wantOrigin: request.OriginPhone, wantDevice: testDeviceID, wantClient: testClientRequestID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v, err := video.NewRoot(p.ID(), "固有値", now)
			if err != nil {
				t.Fatal(err)
			}

			got, err := request.NewRootCreate(request.RootCreate{
				Project:       p,
				Video:         v,
				Template:      tpl,
				Agent:         request.AgentClaudeCode,
				QueuePosition: 1,
				Source:        tt.source,
			}, now)
			if err != nil {
				t.Fatal(err)
			}

			if got.Origin() != tt.wantOrigin || got.Source().DeviceID().String() != tt.wantDevice ||
				got.Source().ClientRequestID() != tt.wantClient {
				t.Errorf("NewRootCreate() origin %q source %+v", got.Origin(), got.Source())
			}
		})
	}
}
