package wifi_test

import (
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifipkg "github.com/zhuzhanyu-der/task-6/internal/wifi"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		interfaces []*wifi.Interface
		mockErr    error
		want       []string
		wantErr    bool
	}{
		{
			name:       "several interfaces",
			interfaces: []*wifi.Interface{{Name: "wlan0"}, {}, {Name: "wlan1"}},
			want:       []string{"wlan0", "", "wlan1"},
		},
		{
			name: "no interfaces",
			want: []string{},
		},
		{
			name:    "interfaces error",
			mockErr: net.ErrClosed,
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(testCase.interfaces, testCase.mockErr).Once()

			service := wifipkg.New(handle)

			got, err := service.GetNames()

			if testCase.wantErr {
				require.ErrorIs(t, err, net.ErrClosed)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.want, got)
		})
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC := net.HardwareAddr{0x02, 0x1A, 0x2B, 0x3C, 0x4D, 0x5E}
	secondMAC := net.HardwareAddr{0x06, 0x7F, 0x8E, 0x9D, 0xAC, 0xBB}

	testCases := []struct {
		name       string
		interfaces []*wifi.Interface
		mockErr    error
		want       []net.HardwareAddr
		wantErr    bool
	}{
		{
			name:       "several interfaces",
			interfaces: []*wifi.Interface{{HardwareAddr: firstMAC}, {}, {HardwareAddr: secondMAC}},
			want:       []net.HardwareAddr{firstMAC, nil, secondMAC},
		},
		{
			name: "no interfaces",
			want: []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			mockErr: net.ErrClosed,
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(testCase.interfaces, testCase.mockErr).Once()

			service := wifipkg.New(handle)

			got, err := service.GetAddresses()

			if testCase.wantErr {
				require.ErrorIs(t, err, net.ErrClosed)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.want, got)
		})
	}
}
