package uid

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/doffy007/iot-monitoring/internal/config"
)

var ErrAssignNewID = errors.New("failed to assign new id")

func NewID() (uint64, error) {
	id, err := sf.NextID()
	if err != nil {
		return 0, ErrAssignNewID
	}
	return id, nil
}

func NewUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	), nil
}

func machineID() (uint16, error) {
	id := config.AppConfig.Sonyflake.MachineID

	if id == 0 {
		return 0, errors.New("machineID not set")
	}

	return id, nil
}
