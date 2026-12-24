package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	mywifi "github.com/uliabundur90-code/task-6/internal/wifi"
)

var errTest = errors.New("test error")

func TestWiFiService(t *testing.T) {
	t.Parallel()

	mac := net.HardwareAddr{1, 2, 3, 4, 5, 6}
	mock := NewWiFiHandle(t)
	service := mywifi.New(mock)

	// успех
	mock.On("Interfaces").Return([]*wifi.Interface{{Name: "wlan0", HardwareAddr: mac}}, nil).Twice()

	addrs, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{mac}, addrs)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0"}, names)

	// ошибка
	mock.On("Interfaces").Return(nil, errTest).Twice()

	_, err = service.GetAddresses()
	require.ErrorIs(t, err, errTest)

	_, err = service.GetNames()
	require.ErrorIs(t, err, errTest)
}
