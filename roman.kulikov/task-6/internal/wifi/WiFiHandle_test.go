package wifi_test

import (
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
	ifaces []*wifi.Interface
	err    error
}

func (h *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	h.Called()

	return h.ifaces, h.err
}

func NewWiFiHandle(t *testing.T) *WiFiHandle {
	t.Helper()

	h := new(WiFiHandle)
	h.Test(t)
	t.Cleanup(func() { h.AssertExpectations(t) })

	return h
}
