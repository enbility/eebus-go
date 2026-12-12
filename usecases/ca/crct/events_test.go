package crct

import (
	"strings"

	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CaCRCTSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.hvacRoomEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = util.Ptr(model.HvacSystemFunctionDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.SetpointDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.SetpointListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.SetpointConstraintsListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)
}

func (s *CaCRCTSuite) Test_hvacRoomConnected_BindsSetpoint() {
	s.sut.hvacRoomConnected(s.hvacRoomEntity)

	var bindings int
	for _, msg := range s.sentMessages {
		if strings.Contains(string(msg), "nodeManagementBindingRequestCall") {
			bindings++
		}
	}
	assert.Equal(s.T(), 1, bindings)
}

func (s *CaCRCTSuite) Test_Failures() {
	s.sut.hvacRoomConnected(s.mockRemoteEntity)

	s.sut.hvacSystemFunctionDescriptionDataUpdate(s.mockRemoteEntity)

	s.sut.setpointDescriptionDataUpdate(s.mockRemoteEntity)
}

func (s *CaCRCTSuite) Test_setpointDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Entity: s.hvacRoomEntity,
	}
	s.sut.setpointDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.SetpointListDataType{})
	s.sut.setpointDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	s.addHvacData()

	// a setpoint not related to this system function is ignored
	payload.Data = util.Ptr(model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{
			{SetpointId: util.Ptr(model.SetpointIdType(3))},
		},
	})
	s.sut.setpointDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{
			{
				SetpointId: util.Ptr(model.SetpointIdType(1)),
				Value:      model.NewScaledNumberType(21),
			},
		},
	})
	s.sut.setpointDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}

func (s *CaCRCTSuite) Test_setpointConstraintsDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Entity: s.hvacRoomEntity,
	}
	s.sut.setpointConstraintsDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.SetpointConstraintsListDataType{})
	s.sut.setpointConstraintsDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	s.addHvacData()

	payload.Data = util.Ptr(model.SetpointConstraintsListDataType{
		SetpointConstraintsData: []model.SetpointConstraintsDataType{
			{SetpointId: util.Ptr(model.SetpointIdType(3))},
		},
	})
	s.sut.setpointConstraintsDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.SetpointConstraintsListDataType{
		SetpointConstraintsData: []model.SetpointConstraintsDataType{
			{
				SetpointId:       util.Ptr(model.SetpointIdType(1)),
				SetpointRangeMin: model.NewScaledNumberType(16),
			},
		},
	})
	s.sut.setpointConstraintsDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}

func (s *CaCRCTSuite) Test_setpointRelationDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Entity:     s.hvacRoomEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       util.Ptr(model.HvacSystemFunctionSetpointRelationListDataType{}),
	}
	s.sut.HandleEvent(payload)
	assert.True(s.T(), s.eventCalled)
}
