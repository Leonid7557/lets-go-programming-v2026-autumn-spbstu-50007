package wifi_test

import (
	"io/fs"
	"net"
	"testing"

	mdlayherwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	"stepan.burlachenko/task-6/internal/wifi"
)

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	interfaces := []*mdlayherwifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

	service := wifi.New(mock)
	result, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, result)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, nil).Once()

	service := wifi.New(mock)
	result, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, result)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, fs.ErrPermission).Once()

	service := wifi.New(mock)
	result, err := service.GetNames()

	require.ErrorIs(t, err, fs.ErrPermission)
	require.Nil(t, result)
}

func TestGetAddressesSuccess(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}
	second := net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}
	interfaces := []*mdlayherwifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

	service := wifi.New(mock)
	result, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, result)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, nil).Once()

	service := wifi.New(mock)
	result, err := service.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, result)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, fs.ErrPermission).Once()

	service := wifi.New(mock)
	result, err := service.GetAddresses()

	require.ErrorIs(t, err, fs.ErrPermission)
	require.Nil(t, result)
}
