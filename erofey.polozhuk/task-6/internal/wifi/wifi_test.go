package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/pouya350/task-6/internal/wifi"
)

var errInterfacesFailed = errors.New("interfaces failed")

func twoInterfaces() []*mdwifi.Interface {
	return []*mdwifi.Interface{
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}},
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}},
	}
}

func serviceWith(t *testing.T, interfaces []*mdwifi.Interface, err error) wifi.WiFiService {
	t.Helper()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, err).Once()

	return wifi.New(handle)
}

func TestGetAddressesReturnsAll(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, twoInterfaces(), nil).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{
		{0x02, 0x00, 0x00, 0x00, 0x00, 0x01},
		{0x02, 0x00, 0x00, 0x00, 0x00, 0x02},
	}, got)
}

func TestGetAddressesNoInterfaces(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, []*mdwifi.Interface{}, nil).GetAddresses()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetAddressesFails(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, nil, errInterfacesFailed).GetAddresses()

	require.ErrorIs(t, err, errInterfacesFailed)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, got)
}

func TestGetNamesReturnsAll(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, twoInterfaces(), nil).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, got)
}

func TestGetNamesNoInterfaces(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, []*mdwifi.Interface{}, nil).GetNames()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetNamesFails(t *testing.T) {
	t.Parallel()

	got, err := serviceWith(t, nil, errInterfacesFailed).GetNames()

	require.ErrorIs(t, err, errInterfacesFailed)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, got)
}
