package ohpcf

import (
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
	"time"
)

func (s *CemOhPCFSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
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

	// test scenario gate rejects data changes without scenarios
	payload.Data = util.Ptr(model.SmartEnergyManagementPsDataType{})
	s.sut.HandleEvent(payload)

	s.setUpUseCaseScenarios()

	payload.Entity = s.monitoredEntity
	payload.Data = util.Ptr(model.SmartEnergyManagementPsDataType{})
	s.sut.HandleEvent(payload)
}

func (s *CemOhPCFSuite) setUpUseCaseScenarios() {
	address := &model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}
	nodeFeature := s.remoteDevice.FeatureByAddress(address)

	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{},
		model.UseCaseActorTypeCompressor,
		model.UseCaseNameTypeOptimizationOfSelfConsumptionByHeatPumpCompressorFlexibility,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	payload := spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.monitoredEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.NodeManagementUseCaseDataType{},
	}
	s.sut.UseCaseBase.HandleEvent(payload)
}

func (s *CemOhPCFSuite) Test_loadSmartEnergyManagementPsDataType() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.mockRemoteEntity,
	}

	data := &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				State: &model.PowerSequenceStateDataType{
					State: util.Ptr(model.PowerSequenceStateTypeInactive),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				PowerTimeSlot: []model.SmartEnergyManagementPsPowerTimeSlotType{{
					ValueList: &model.SmartEnergyManagementPsPowerTimeSlotValueListType{
						Value: []model.PowerTimeSlotValueDataType{{
							Value:     model.NewScaledNumberType(1004),
							ValueType: util.Ptr(model.PowerTimeSlotValueTypeTypePower),
						}},
					},
				}},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				PowerTimeSlot: []model.SmartEnergyManagementPsPowerTimeSlotType{{
					ValueList: &model.SmartEnergyManagementPsPowerTimeSlotValueListType{
						Value: []model.PowerTimeSlotValueDataType{{
							Value:     model.NewScaledNumberType(10432),
							ValueType: util.Ptr(model.PowerTimeSlotValueTypeTypePowerMax),
						}},
					},
				}},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				OperatingConstraintsInterrupt: &model.OperatingConstraintsInterruptDataType{
					IsStoppable: util.Ptr(true),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				OperatingConstraintsInterrupt: &model.OperatingConstraintsInterruptDataType{
					IsPausable: util.Ptr(true),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				Schedule: &model.PowerSequenceScheduleDataType{
					StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(time.Time{}),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				State: &model.PowerSequenceStateDataType{
					State: util.Ptr(model.PowerSequenceStateTypeInvalid),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				OperatingConstraintsDuration: &model.OperatingConstraintsDurationDataType{
					ActiveDurationMin: model.NewDurationType(1000),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false

	data = &model.SmartEnergyManagementPsDataType{
		Alternatives: []model.SmartEnergyManagementPsAlternativesType{{
			PowerSequence: []model.SmartEnergyManagementPsPowerSequenceType{{
				OperatingConstraintsDuration: &model.OperatingConstraintsDurationDataType{
					PauseDurationMin: model.NewDurationType(1000),
				},
			}},
		}},
	}
	payload.Data = data
	s.sut.loadSmartEnergyManagementPsDataType(payload)
	assert.True(s.T(), s.eventCalled)
}
