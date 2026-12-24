package wifi_test

import (
	"fmt"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type testingT interface {
	mock.TestingT
	Cleanup(fn func())
}

type MockWiFi struct {
	mock.Mock
}

func (_m *MockWiFi) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	var r0 []*wifi.Interface
	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		r0 = rf()
	} else if val, ok := ret.Get(0).([]*wifi.Interface); ok {
		r0 = val
	}

	var r1 error
	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else if err := ret.Error(1); err != nil {
		r1 = fmt.Errorf("mock Interfaces: %w", err)
	}

	return r0, r1
}

func NewWiFi(t testingT) *MockWiFi {
	mockObj := &MockWiFi{}
	mockObj.Mock.Test(t)

	t.Cleanup(func() { mockObj.AssertExpectations(t) })

	return mockObj
}
