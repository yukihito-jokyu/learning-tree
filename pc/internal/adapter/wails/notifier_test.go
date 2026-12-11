package wails

import (
	"maps"
	"testing"
)

// recordEmitter は、送った知らせの名前と data を残す。
type recordEmitter struct {
	name string
	data []any
}

func (e *recordEmitter) Emit(name string, data ...any) bool {
	e.name = name
	e.data = data

	return true
}

func TestNotifier_QueueChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		requestID string
		want      map[string]string
	}{
		{name: "依頼が変わったら request_id を入れる", requestID: "r1", want: map[string]string{"request_id": "r1"}},
		{name: "運転の状態の変化（依頼の ID が空）は request_id を入れない", requestID: "", want: map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			events := &recordEmitter{}
			NewNotifier(events).QueueChanged(t.Context(), tt.requestID)

			if events.name != eventQueueChanged || len(events.data) != 1 {
				t.Fatalf("送った知らせ = %q %v, want %q と data 1つ", events.name, events.data, eventQueueChanged)
			}

			got, ok := events.data[0].(map[string]string)
			if !ok || !maps.Equal(got, tt.want) {
				t.Errorf("data = %#v, want %#v", events.data[0], tt.want)
			}
		})
	}
}

func TestNotifier_RelayConnectionChanged(t *testing.T) {
	t.Parallel()

	events := &recordEmitter{}
	NewNotifier(events).RelayConnectionChanged(t.Context(), "connected")

	if events.name != eventConnectionChanged || len(events.data) != 1 {
		t.Fatalf("送った知らせ = %q %v, want %q と data 1つ", events.name, events.data, eventConnectionChanged)
	}

	want := map[string]string{"state": "connected"}
	if got, ok := events.data[0].(map[string]string); !ok || !maps.Equal(got, want) {
		t.Errorf("data = %#v, want %#v", events.data[0], want)
	}
}

func TestNotifier_DevicePaired(t *testing.T) {
	t.Parallel()

	events := &recordEmitter{}
	NewNotifier(events).DevicePaired(t.Context(), "d1", "Pixel 8")

	if events.name != eventDevicePaired || len(events.data) != 1 {
		t.Fatalf("送った知らせ = %q %v, want %q と data 1つ", events.name, events.data, eventDevicePaired)
	}

	want := map[string]string{"device_id": "d1", "name": "Pixel 8"}
	if got, ok := events.data[0].(map[string]string); !ok || !maps.Equal(got, want) {
		t.Errorf("data = %#v, want %#v", events.data[0], want)
	}
}

func TestNotifier_DeviceUnpaired(t *testing.T) {
	t.Parallel()

	events := &recordEmitter{}
	NewNotifier(events).DeviceUnpaired(t.Context(), "d1")

	if events.name != "device_unpaired" || len(events.data) != 1 {
		t.Fatalf("送った知らせ = %q %v, want %q と data 1つ", events.name, events.data, "device_unpaired")
	}

	want := map[string]string{"device_id": "d1"}
	if got, ok := events.data[0].(map[string]string); !ok || !maps.Equal(got, want) {
		t.Errorf("data = %#v, want %#v", events.data[0], want)
	}
}
