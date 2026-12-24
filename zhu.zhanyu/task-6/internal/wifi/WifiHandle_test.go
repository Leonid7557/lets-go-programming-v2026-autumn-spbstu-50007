package wifi_test

import (
	wifi "github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

type MockWiFiHandleExpecter struct {
	mock *mock.Mock
}

func (_m *MockWiFiHandle) EXPECT() *MockWiFiHandleExpecter {
	return &MockWiFiHandleExpecter{mock: &_m.Mock}
}

func (_m *MockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var r0 []*wifi.Interface

	var r1 error

	if rf, ok := ret.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return rf()
	}

	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		r0 = rf()
	} else if value, ok := ret.Get(0).([]*wifi.Interface); ok {
		r0 = value
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1 //nolint:wrapcheck
}

type MockWiFiHandleInterfacesCall struct {
	*mock.Call
}

func (_e *MockWiFiHandleExpecter) Interfaces() *MockWiFiHandleInterfacesCall {
	return &MockWiFiHandleInterfacesCall{Call: _e.mock.On("Interfaces")}
}

func (_c *MockWiFiHandleInterfacesCall) Run(run func()) *MockWiFiHandleInterfacesCall {
	_c.Call.Run(func(args mock.Arguments) {
		run()
	})

	return _c
}

func (_c *MockWiFiHandleInterfacesCall) Return(
	interfaces []*wifi.Interface,
	err error,
) *MockWiFiHandleInterfacesCall {
	_c.Call.Return(interfaces, err)

	return _c
}

func (_c *MockWiFiHandleInterfacesCall) RunAndReturn(
	run func() ([]*wifi.Interface, error),
) *MockWiFiHandleInterfacesCall {
	_c.Call.Return(run)

	return _c
}

type handleTestingT interface {
	mock.TestingT
	Cleanup(cleanup func())
}

func NewMockWiFiHandle(t handleTestingT) *MockWiFiHandle {
	mock := &MockWiFiHandle{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
