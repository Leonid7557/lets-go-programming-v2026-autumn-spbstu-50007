package wifi_test

import (
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/MrMAROdev/task-6/internal/wifi"
)

func client(t *testing.T, ifaces []*wifi.Interface, err error) service.WiFiService {
	t.Helper()

	h := NewWiFiHandle(t)
	h.ifaces = ifaces
	h.err = err
	h.On("Interfaces").Once()

	return service.New(h)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	ifaces := []*wifi.Interface{{Name: "wlan0"}, {}, {Name: "wlan1"}}
	got, err := client(t, ifaces, nil).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "", "wlan1"}, got)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1 := net.HardwareAddr{0, 1, 2, 3, 4, 5}
	mac2 := net.HardwareAddr{6, 7, 8, 9, 10, 11}
	ifaces := []*wifi.Interface{{HardwareAddr: mac1}, {}, {HardwareAddr: mac2}}
	got, err := client(t, ifaces, nil).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{mac1, nil, mac2}, got)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	got, err := client(t, nil, nil).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, got)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	got, err := client(t, nil, net.ErrClosed).GetNames()
	require.ErrorIs(t, err, net.ErrClosed)
	require.Nil(t, got)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	got, err := client(t, nil, nil).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, got)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	got, err := client(t, nil, net.ErrClosed).GetAddresses()
	require.ErrorIs(t, err, net.ErrClosed)
	require.Nil(t, got)
}
