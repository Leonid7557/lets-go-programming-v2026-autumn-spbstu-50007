package wifi_test

import (
	"io/fs"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/osirust/task-6/internal/wifi"
)

type mockWiFi struct {
	interfaces []*wifi.Interface
	err        error
	calls      int
}

func (m *mockWiFi) Interfaces() ([]*wifi.Interface, error) {
	m.calls++

	return m.interfaces, m.err
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	device := &mockWiFi{interfaces: []*wifi.Interface{
		{Name: "wlan1"},
		{Name: "wlan0"},
	}}

	names, err := service.New(device).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan1", "wlan0"}, names)
	require.Equal(t, 1, device.calls)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{2, 0, 0, 0, 0, 2}
	device := &mockWiFi{interfaces: []*wifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}}

	addresses, err := service.New(device).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	require.Equal(t, 1, device.calls)
}

func TestNoInterfaces(t *testing.T) {
	t.Parallel()

	client := service.New(&mockWiFi{})

	names, err := client.GetNames()
	require.NoError(t, err)
	require.Empty(t, names)

	addresses, err := client.GetAddresses()
	require.NoError(t, err)
	require.Empty(t, addresses)
}

func TestInterfacesError(t *testing.T) {
	t.Parallel()

	client := service.New(&mockWiFi{err: fs.ErrPermission})

	names, err := client.GetNames()
	require.ErrorIs(t, err, fs.ErrPermission)
	require.Nil(t, names)

	addresses, err := client.GetAddresses()
	require.ErrorIs(t, err, fs.ErrPermission)
	require.Nil(t, addresses)
}
