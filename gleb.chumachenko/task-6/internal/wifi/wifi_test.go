package wifi_test

import (
	"net"
	"testing"

	"github.com/Sallle-1/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

const (
	firstName  = "wlan0"
	secondName = "wlan1"
)

type nameCase struct {
	name        string
	mockOnFunc  func(*WiFiHandle)
	want        []string
	errContains string
}

type addressCase struct {
	name        string
	mockOnFunc  func(*WiFiHandle)
	want        []net.HardwareAddr
	errContains string
}

func sampleInterfaces() []*mdwifi.Interface {
	return []*mdwifi.Interface{
		{
			Index:        1,
			Name:         firstName,
			HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 1},
			PHY:          0,
			Device:       1,
			Type:         mdwifi.InterfaceTypeStation,
			Frequency:    2412,
		},
		{
			Index:        2,
			Name:         secondName,
			HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 2},
			PHY:          1,
			Device:       2,
			Type:         mdwifi.InterfaceTypeStation,
			Frequency:    2437,
		},
	}
}

func casesGetNames() []nameCase {
	return []nameCase{
		{
			name:       "two interfaces",
			mockOnFunc: mockInterfaces(sampleInterfaces(), nil),
			want:       []string{firstName, secondName},
		},
		{
			name:       "no interfaces",
			mockOnFunc: mockInterfaces(nil, nil),
			want:       []string{},
		},
		{
			name:        "interfaces error",
			mockOnFunc:  mockInterfaces(nil, net.ErrClosed),
			errContains: "getting interfaces: " + net.ErrClosed.Error(),
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			testCase.mockOnFunc(handle)
			names, err := wifi.New(handle).GetNames()

			helperCheckError(t, err, testCase.errContains)

			require.Equal(t, testCase.want, names)
		})
	}
}

func casesGetAddresses() []addressCase {
	return []addressCase{
		{
			name:       "two addresses",
			mockOnFunc: mockInterfaces(sampleInterfaces(), nil),
			want: []net.HardwareAddr{
				{0x02, 0, 0, 0, 0, 1},
				{0x02, 0, 0, 0, 0, 2},
			},
		},
		{
			name:       "no addresses",
			mockOnFunc: mockInterfaces(nil, nil),
			want:       []net.HardwareAddr{},
		},
		{
			name:        "interfaces error",
			mockOnFunc:  mockInterfaces(nil, net.ErrClosed),
			errContains: "getting interfaces: " + net.ErrClosed.Error(),
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetAddresses() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			testCase.mockOnFunc(handle)
			addrs, err := wifi.New(handle).GetAddresses()

			helperCheckError(t, err, testCase.errContains)

			require.Equal(t, testCase.want, addrs)
		})
	}
}

func mockInterfaces(interfaces []*mdwifi.Interface, err error) func(*WiFiHandle) {
	return func(handle *WiFiHandle) {
		handle.On("Interfaces").Return(interfaces, err).Once()
	}
}

func helperCheckError(t *testing.T, err error, errContains string) {
	t.Helper()

	if errContains != "" {
		require.ErrorContains(t, err, errContains)
	} else {
		require.NoError(t, err)
	}
}
