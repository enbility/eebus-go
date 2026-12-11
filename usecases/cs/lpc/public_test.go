package lpc

import (
	"time"

	ucapi "github.com/enbility/eebus-go/usecases/api"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CsLPCSuite) Test_ConsumptionLimit() {
	limit, err := s.sut.ConsumptionLimit()
	assert.Equal(s.T(), 0.0, limit.Value)
	assert.Nil(s.T(), err)

	newLimit := ucapi.LoadLimit{
		Duration:     time.Duration(time.Hour * 2),
		IsActive:     true,
		IsChangeable: true,
		Value:        16,
	}
	err = s.sut.SetConsumptionLimit(newLimit)
	assert.Nil(s.T(), err)

	limit, err = s.sut.ConsumptionLimit()
	assert.Equal(s.T(), 16.0, limit.Value)
	assert.Nil(s.T(), err)
}

func (s *CsLPCSuite) Test_PendingConsumptionLimits() {
	data := s.sut.PendingConsumptionLimits()
	assert.Equal(s.T(), 0, len(data))

	msgCounter := model.MsgCounterType(500)

	msg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(msgCounter),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(1)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg)

	data = s.sut.PendingConsumptionLimits()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyConsumptionLimit(model.MsgCounterType(499), true, "")

	data = s.sut.PendingConsumptionLimits()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyConsumptionLimit(msgCounter, false, "leave me alone")

	data = s.sut.PendingConsumptionLimits()
	assert.Equal(s.T(), 0, len(data))
}

func (s *CsLPCSuite) Test_Failsafe() {
	limit, changeable, err := s.sut.FailsafeConsumptionActivePowerLimit()
	assert.Equal(s.T(), 0.0, limit)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeConsumptionActivePowerLimit(10, false)
	assert.Nil(s.T(), err)

	limit, changeable, err = s.sut.FailsafeConsumptionActivePowerLimit()
	assert.Equal(s.T(), 10.0, limit)
	assert.Equal(s.T(), false, changeable)
	assert.Nil(s.T(), err)

	// The actual tests of the functionality is located in the util package
	duration, changeable, err := s.sut.FailsafeDurationMinimum()
	assert.Equal(s.T(), time.Duration(0), duration)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeDurationMinimum(time.Duration(time.Hour*1), true)
	assert.NotNil(s.T(), err)

	err = s.sut.SetFailsafeDurationMinimum(time.Duration(time.Hour*2), true)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeConsumptionActivePowerLimit(10, true)
	assert.Nil(s.T(), err)

	limit, changeable, err = s.sut.FailsafeConsumptionActivePowerLimit()
	assert.Equal(s.T(), 10.0, limit)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	duration, changeable, err = s.sut.FailsafeDurationMinimum()
	assert.Equal(s.T(), time.Duration(time.Hour*2), duration)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)
}

func (s *CsLPCSuite) Test_Heartbeat() {
	assert.Nil(s.T(), s.sut.heartbeatEntity)

	value := s.sut.IsHeartbeatWithinDuration()
	assert.False(s.T(), value)

	s.sut.heartbeatEntity = s.monitoredEntity

	// the remote clock is behind, only the local receipt time counts
	data := &model.DeviceDiagnosisHeartbeatDataType{
		Timestamp:        model.NewAbsoluteOrRelativeTimeTypeFromTime(time.Now().Add(-3 * time.Minute)),
		HeartbeatCounter: util.Ptr(uint64(1)),
		HeartbeatTimeout: model.NewDurationType(time.Second * 120),
	}
	remoteDiagServer := s.monitoredEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	assert.NotNil(s.T(), remoteDiagServer)
	_, err := remoteDiagServer.UpdateData(true, model.FunctionTypeDeviceDiagnosisHeartbeatData, data, nil, nil)
	assert.Nil(s.T(), err)

	s.sut.HandleEvent(spineapi.EventPayload{
		Device:        s.monitoredEntity.Device(),
		Entity:        s.monitoredEntity,
		EventType:     spineapi.EventTypeDataChange,
		ChangeType:    spineapi.ElementChangeUpdate,
		Function:      model.FunctionTypeDeviceDiagnosisHeartbeatData,
		CmdClassifier: util.Ptr(model.CmdClassifierTypeNotify),
		Data:          data,
	})

	value = s.sut.IsHeartbeatWithinDuration()
	assert.True(s.T(), value)

	s.sut.heartbeatReceived = time.Now().Add(-121 * time.Second)
	value = s.sut.IsHeartbeatWithinDuration()
	assert.False(s.T(), value)

	s.sut.StopHeartbeat()
	s.sut.StartHeartbeat()
}

func (s *CsLPCSuite) Test_ConsumptionNominalMax() {
	value, err := s.sut.ConsumptionNominalMax()
	assert.Equal(s.T(), 0.0, value)
	assert.NotNil(s.T(), err)

	err = s.sut.SetConsumptionNominalMax(10)
	assert.Nil(s.T(), err)

	value, err = s.sut.ConsumptionNominalMax()
	assert.Equal(s.T(), 10.0, value)
	assert.Nil(s.T(), err)
}

func (s *CsLPCSuite) Test_PendingDeviceConfigurations() {
	data := s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 0, len(data))

	msgCounter := model.MsgCounterType(500)

	msg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(msgCounter),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
						Value: &model.DeviceConfigurationKeyValueValueType{
							ScaledNumber: model.NewScaledNumberType(1000),
						},
						IsValueChangeable: util.Ptr(true),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.deviceConfigurationWriteCB(msg)

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyDeviceConfiguration(model.MsgCounterType(499), true, "")

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyDeviceConfiguration(msgCounter, false, "leave me alone")

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 0, len(data))
}
