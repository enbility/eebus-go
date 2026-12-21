package usecase

import (
	"sync"

	"github.com/enbility/eebus-go/api"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

// spine-go runs the event handlers in goroutines, so two updates of the
// use case data can be handled at the same time. Run with -race.
func (s *UseCaseSuite) Test_ConcurrentUseCaseDataUpdate() {
	unsorted := []model.FeatureTypeType{
		model.FeatureTypeTypeMeasurement,
		model.FeatureTypeTypeLoadControl,
		model.FeatureTypeTypeElectricalConnection,
	}
	s.uc.useCaseScenarios = []api.UseCaseScenario{
		{Scenario: 1, ServerFeatures: append([]model.FeatureTypeType{}, unsorted...)},
	}

	feature := s.monitoredEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	nodeFeature := s.remoteDevice.FeatureByAddress(&model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	})
	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(*feature.Address(), model.UseCaseActorTypeEV, useCaseName,
		"1.0.0", "release", true, []model.UseCaseScenarioSupportType{1})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.uc.useCaseDataUpdate(spineapi.EventPayload{Device: s.remoteDevice})
		}()
	}
	wg.Wait()

	assert.Equal(s.T(), unsorted, s.uc.useCaseScenarios[0].ServerFeatures)
}
