package lpp

import (
	"time"

	"github.com/enbility/eebus-go/usecases/internal"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CsLPPSuite) Test_loadControlServerAndLimitId() {
	lc, _, err := s.sut.loadControlServerAndLimitId()
	assert.NotNil(s.T(), lc)
	assert.Nil(s.T(), err)

	f := s.sut.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	f.UpdateData(model.FunctionTypeLoadControlLimitDescriptionListData, &model.LoadControlLimitDescriptionListDataType{}, nil, nil)
	lc, _, err = s.sut.loadControlServerAndLimitId()
	assert.NotNil(s.T(), lc)
	assert.NotNil(s.T(), err)

	s.sut.LocalEntity = nil
	lc, _, err = s.sut.loadControlServerAndLimitId()
	assert.Nil(s.T(), lc)
	assert.NotNil(s.T(), err)
}

func (s *CsLPPSuite) Test_loadControlWriteCB() {
	msg := &spineapi.Message{}

	s.sut.loadControlWriteCB(msg)

	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(500)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg)

	msg.Cmd = model.CmdType{
		LoadControlLimitListData: &model.LoadControlLimitListDataType{
			LoadControlLimitData: []model.LoadControlLimitDataType{},
		},
	}

	s.sut.loadControlWriteCB(msg)

	msg.Cmd = model.CmdType{
		LoadControlLimitListData: &model.LoadControlLimitListDataType{
			LoadControlLimitData: []model.LoadControlLimitDataType{
				{},
			},
		},
	}

	s.sut.loadControlWriteCB(msg)

	msg.Cmd = model.CmdType{
		LoadControlLimitListData: &model.LoadControlLimitListDataType{
			LoadControlLimitData: []model.LoadControlLimitDataType{
				{
					LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
					IsLimitActive: util.Ptr(true),
					Value:         model.NewScaledNumberType(1000),
					TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
				},
			},
		},
	}

	s.sut.loadControlWriteCB(msg)
}

func (s *CsLPPSuite) Test_deviceConfigurationWriteCB() {
	// Header missing
	msg := &spineapi.Message{}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// MsgCounter missing
	msg = &spineapi.Message{RequestHeader: &model.HeaderType{}}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Message is invalid (DeviceConfigurationKeyValueData missing)
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(600)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Unrelated KeyId
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(603)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(2)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Failsafe production active power limit write -> approval required.
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(603)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false

	// Failsafe duration minimum write -> approval required.
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(604)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false
}

func (s *CsLPPSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CsLPPSuite) Test_PendingWritesExpire() {
	timeout := internal.WriteApprovalTimeout
	internal.WriteApprovalTimeout = 10 * time.Millisecond
	defer func() { internal.WriteApprovalTimeout = timeout }()

	limitMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(900)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	configMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(901)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
						Value: &model.DeviceConfigurationKeyValueValueType{
							ScaledNumber: model.NewScaledNumberType(1000),
						},
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(limitMsg)
	s.sut.deviceConfigurationWriteCB(configMsg)
	assert.Equal(s.T(), 1, len(s.sut.PendingProductionLimits()))
	assert.Equal(s.T(), 1, len(s.sut.PendingDeviceConfigurations()))

	// spine has rejected both writes after the timeout, so they are no longer pending
	sut := s.sut // the condition goroutine may outlive the assertion
	assert.Eventually(s.T(), func() bool {
		return len(sut.PendingProductionLimits()) == 0 && len(sut.PendingDeviceConfigurations()) == 0
	}, time.Second, 10*time.Millisecond)
}
