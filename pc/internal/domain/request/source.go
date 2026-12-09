package request

import (
	"uuid"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
)

// Source は、依頼を頼んだ端末（設計書の requests.origin・device_id・client_request_id）。ゼロの値は PC の画面で、
// スマホから「スマホの操作を取り次ぐ」で頼んだ依頼は、取り次ぎ役が付けたスマホの ID と、スマホが作った client_request_id を持つ。
type Source struct {
	deviceID        device.ID
	clientRequestID string
}

// NewPhoneSource は、スマホから頼んだ依頼の頼み手を作る。deviceID がスマホの ID（UUID の版4）でなければ device.ErrInvalidDeviceID、
// clientRequestID が UUID でなければ ErrInvalidClientRequestID を返す。UUID の表記の揺れは小文字のハイフン区切りにそろえる。
func NewPhoneSource(deviceID, clientRequestID string) (Source, error) {
	id, err := device.ParseID(deviceID)
	if err != nil {
		return Source{}, err
	}

	u, err := uuid.Parse(clientRequestID)
	if err != nil {
		return Source{}, ErrInvalidClientRequestID
	}

	return Source{deviceID: id, clientRequestID: u.String()}, nil
}

// Origin は、頼んだ端末の種類を返す。
func (s Source) Origin() Origin {
	if s.deviceID == "" {
		return OriginPC
	}

	return OriginPhone
}

// DeviceID は、頼んだスマホの ID を返す。PC の画面から頼んだ依頼では空。
func (s Source) DeviceID() device.ID { return s.deviceID }

// ClientRequestID は、スマホが作った依頼の UUID を返す。PC の画面から頼んだ依頼では空。
func (s Source) ClientRequestID() string { return s.clientRequestID }
