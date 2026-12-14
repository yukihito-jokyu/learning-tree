package usecase

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// fakeDeviceRepository は、つないだスマホの記録を id ごとに持つ。addErr・findErr・listErr・updateErr・lastSeenErr を設定すると、
// そのメソッドがそれを返す。Update は渡された値の写しを置き、渡した集約を後から変えても記録は変わらない。
type fakeDeviceRepository struct {
	mu        sync.Mutex
	devices   map[device.ID]*device.Device
	addErr    error
	findErr   error
	listErr   error
	updateErr error
	// lastSeenErr を設定すると、UpdateLastSeen がそれを返す
	lastSeenErr error
}

func newFakeDeviceRepository(devices ...*device.Device) *fakeDeviceRepository {
	r := &fakeDeviceRepository{devices: map[device.ID]*device.Device{}}
	for _, d := range devices {
		r.devices[d.ID()] = d
	}

	return r
}

func (r *fakeDeviceRepository) Add(_ context.Context, d *device.Device) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.addErr != nil {
		return false, r.addErr
	}

	if _, ok := r.devices[d.ID()]; ok {
		return false, nil
	}

	r.devices[d.ID()] = d

	return true, nil
}

func (r *fakeDeviceRepository) Find(_ context.Context, id device.ID) (*device.Device, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.findErr != nil {
		return nil, r.findErr
	}

	d, ok := r.devices[id]
	if !ok {
		return nil, device.ErrNotFound
	}

	return copyDevice(d), nil
}

func (r *fakeDeviceRepository) ListPaired(_ context.Context) ([]*device.Device, error) {
	return r.list(device.StatePaired)
}

func (r *fakeDeviceRepository) ListRevoked(_ context.Context) ([]*device.Device, error) {
	return r.list(device.StateRevoked)
}

func (r *fakeDeviceRepository) Update(_ context.Context, d *device.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.updateErr != nil {
		return r.updateErr
	}

	if _, ok := r.devices[d.ID()]; !ok {
		return device.ErrNotFound
	}

	r.devices[d.ID()] = copyDevice(d)

	return nil
}

func (r *fakeDeviceRepository) UpdateLastSeen(_ context.Context, d *device.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.lastSeenErr != nil {
		return r.lastSeenErr
	}

	if _, ok := r.devices[d.ID()]; !ok {
		return device.ErrNotFound
	}

	r.devices[d.ID()] = copyDevice(d)

	return nil
}

// stored は、id の行の今の値を返す。無ければ nil。
func (r *fakeDeviceRepository) stored(id device.ID) *device.Device {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.devices[id]
}

// list は、state の行をつないだ順（同じ時刻なら id の順）に、写しで返す。
func (r *fakeDeviceRepository) list(state device.State) ([]*device.Device, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.listErr != nil {
		return nil, r.listErr
	}

	var out []*device.Device

	for _, d := range r.devices {
		if d.State() == state {
			out = append(out, copyDevice(d))
		}
	}

	slices.SortFunc(out, func(a, b *device.Device) int {
		return cmp.Or(a.PairedAt().Compare(b.PairedAt()), strings.Compare(a.ID().String(), b.ID().String()))
	})

	return out, nil
}

func copyDevice(d *device.Device) *device.Device {
	return device.Reconstruct(device.Record{
		ID:          d.ID(),
		Name:        d.Name(),
		State:       d.State(),
		RelaySynced: d.RelaySynced(),
		PairedAt:    d.PairedAt(),
		RevokedAt:   d.RevokedAt(),
		LastSeenAt:  d.LastSeenAt(),
	})
}

// fakeDeviceRelay は、取り次ぎ役へ送った revoke_device の device_id を順に残し、err を返す。
type fakeDeviceRelay struct {
	mu   sync.Mutex
	sent []string
	err  error
}

func (c *fakeDeviceRelay) RevokeDevice(_ context.Context, deviceID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.sent = append(c.sent, deviceID)

	return c.err
}

// fakeDeviceNotifier は、スマホをつないだ知らせを「<device_id> <name>」、外した知らせを device_id、文の知らせを文のまま、
// 受けた順に残す。
type fakeDeviceNotifier struct {
	mu       sync.Mutex
	paired   []string
	unpaired []string
	notices  []string
}

func (n *fakeDeviceNotifier) DevicePaired(_ context.Context, deviceID, name string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.paired = append(n.paired, deviceID+" "+name)
}

func (n *fakeDeviceNotifier) DeviceUnpaired(_ context.Context, deviceID string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.unpaired = append(n.unpaired, deviceID)
}

func (n *fakeDeviceNotifier) Notice(_ context.Context, message string, _ error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.notices = append(n.notices, message)
}

// fakeDeviceRequestReader は、スマホごとの最後の依頼の時刻を持つ。err を設定すると、LastCreatedAtByDevice がそれを返す。
type fakeDeviceRequestReader struct {
	last map[device.ID]time.Time
	err  error
}

var _ DeviceRequestReader = (*fakeDeviceRequestReader)(nil)

// newFakeDeviceRequestReader は、スマホの id の文字列ごとの時刻 last から fakeDeviceRequestReader を作る。
func newFakeDeviceRequestReader(t *testing.T, last map[string]time.Time) *fakeDeviceRequestReader {
	t.Helper()

	r := &fakeDeviceRequestReader{last: map[device.ID]time.Time{}}
	for raw, at := range last {
		id, err := device.ParseID(raw)
		if err != nil {
			t.Fatalf("device.ParseID(%q) error = %v", raw, err)
		}

		r.last[id] = at
	}

	return r
}

func (r *fakeDeviceRequestReader) LastCreatedAtByDevice(context.Context) (map[device.ID]time.Time, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.last, nil
}
