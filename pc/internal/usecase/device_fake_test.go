package usecase

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// fakeDeviceRepository は、つないだスマホの記録を id ごとに持つ。addErr・listErr・updateErr を設定すると、そのメソッドがそれを返す。
type fakeDeviceRepository struct {
	devices   map[device.ID]*device.Device
	addErr    error
	listErr   error
	updateErr error
	// findErr と lastSeenErr を設定すると、Find と UpdateLastSeen がそれを返す
	findErr     error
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
	if r.addErr != nil {
		return false, r.addErr
	}

	if _, ok := r.devices[d.ID()]; ok {
		return false, nil
	}

	r.devices[d.ID()] = d

	return true, nil
}

func (r *fakeDeviceRepository) ListPaired(_ context.Context) ([]*device.Device, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}

	var out []*device.Device

	for _, d := range r.devices {
		if d.State() == device.StatePaired {
			out = append(out, d)
		}
	}

	slices.SortFunc(out, func(a, b *device.Device) int { return strings.Compare(a.ID().String(), b.ID().String()) })

	return out, nil
}

func (r *fakeDeviceRepository) Update(_ context.Context, d *device.Device) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	if _, ok := r.devices[d.ID()]; !ok {
		return device.ErrNotFound
	}

	r.devices[d.ID()] = d

	return nil
}

// fakeDeviceNotifier は、スマホをつないだ知らせを「<device_id> <name>」、文の知らせを文のまま、受けた順に残す。
type fakeDeviceNotifier struct {
	mu      sync.Mutex
	paired  []string
	notices []string
}

func (n *fakeDeviceNotifier) DevicePaired(_ context.Context, deviceID, name string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.paired = append(n.paired, deviceID+" "+name)
}

func (n *fakeDeviceNotifier) Notice(_ context.Context, message string, _ error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.notices = append(n.notices, message)
}

func (r *fakeDeviceRepository) Find(_ context.Context, id device.ID) (*device.Device, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}

	d, ok := r.devices[id]
	if !ok {
		return nil, device.ErrNotFound
	}

	return d, nil
}

func (r *fakeDeviceRepository) UpdateLastSeen(_ context.Context, d *device.Device) error {
	if r.lastSeenErr != nil {
		return r.lastSeenErr
	}

	if _, ok := r.devices[d.ID()]; !ok {
		return device.ErrNotFound
	}

	r.devices[d.ID()] = d

	return nil
}
