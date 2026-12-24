package wifi_test

import (
	"net"
	"testing"

	"github.com/Voresot/task-6/internal/wifi"
	wifidata "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type adapterSample struct {
	label     string
	adapters  []*wifidata.Interface
	names     []string
	addresses []net.HardwareAddr
	err       error
}

func TestEnumeratingAdapterNames(t *testing.T) {
	t.Parallel()

	for _, sample := range adapterSamples() {
		t.Run(sample.label, func(t *testing.T) {
			t.Parallel()

			names, err := inventoryFrom(t, sample).GetNames()
			if sample.err != nil {
				require.ErrorIs(t, err, sample.err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, sample.names, names)
		})
	}
}

func TestEnumeratingAdapterAddresses(t *testing.T) {
	t.Parallel()

	for _, sample := range adapterSamples() {
		t.Run(sample.label, func(t *testing.T) {
			t.Parallel()

			addresses, err := inventoryFrom(t, sample).GetAddresses()
			if sample.err != nil {
				require.ErrorIs(t, err, sample.err)
				require.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			require.Equal(t, sample.addresses, addresses)
		})
	}
}

func inventoryFrom(t *testing.T, sample adapterSample) wifi.WiFiService {
	t.Helper()

	handle := NewInterfaceProbe(t)
	handle.On("Interfaces").Return(sample.adapters, sample.err).Once()

	return wifi.New(handle)
}

func adapterSamples() []adapterSample {
	first := net.HardwareAddr{0x02, 0x31, 0x14, 0x15, 0x92, 0x65}
	second := net.HardwareAddr{0x02, 0x72, 0x30, 0x56, 0x34, 0x11}

	return []adapterSample{
		{
			label: "adapters_in_driver_order",
			adapters: []*wifidata.Interface{
				{Name: "wlan_lab2", HardwareAddr: first},
				{Name: "wlan_lab0", HardwareAddr: second},
			},
			names:     []string{"wlan_lab2", "wlan_lab0"},
			addresses: []net.HardwareAddr{first, second},
		},
		{
			label:     "driver_returns_no_adapters",
			names:     []string{},
			addresses: []net.HardwareAddr{},
		},
		{
			label: "driver_is_closed",
			err:   net.ErrClosed,
		},
	}
}
