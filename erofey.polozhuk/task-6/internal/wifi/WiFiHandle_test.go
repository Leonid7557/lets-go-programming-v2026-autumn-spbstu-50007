package wifi_test

import (
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func (_m *WiFiHandle) Interfaces() ([]*mdwifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	interfaces, _ := ret.Get(0).([]*mdwifi.Interface)
	err, _ := ret.Get(1).(error)

	return interfaces, err
}

func NewWiFiHandle(t interface {
	mock.TestingT
	Cleanup(cleanupFunc func())
},
) *WiFiHandle {
	handle := &WiFiHandle{}
	handle.Mock.Test(t)

	t.Cleanup(func() { handle.AssertExpectations(t) })

	return handle
}
