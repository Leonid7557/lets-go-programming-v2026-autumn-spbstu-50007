package wifi_test

import (
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type InterfaceProbe struct {
	mock.Mock
}

func (probe *InterfaceProbe) Interfaces() ([]*wifi.Interface, error) {
	results := probe.Called()
	if len(results) == 0 {
		panic("missing result for Interfaces")
	}

	if reply, ok := results.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return reply()
	}

	var adapters []*wifi.Interface

	switch value := results.Get(0).(type) {
	case []*wifi.Interface:
		adapters = value
	case func() []*wifi.Interface:
		adapters = value()
	case nil:
	default:
		panic("unexpected adapter list in Interfaces mock")
	}

	switch value := results.Get(1).(type) {
	case error:
		return adapters, value
	case func() error:
		return adapters, value()
	case nil:
		return adapters, nil
	default:
		panic("unexpected error value in Interfaces mock")
	}
}

func NewInterfaceProbe(t *testing.T) *InterfaceProbe {
	t.Helper()

	probe := &InterfaceProbe{}
	probe.Mock.Test(t)

	t.Cleanup(func() { probe.AssertExpectations(t) })

	return probe
}
