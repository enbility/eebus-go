package lpc

import (
	spinemocks "github.com/enbility/spine-go/mocks"
	"github.com/enbility/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *EgLPCSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *EgLPCSuite) Test_IsCompatibleEntityType_BatterySystem() {
	entity := spinemocks.NewEntityRemoteInterface(s.T())
	entity.EXPECT().EntityType().Return(model.EntityTypeTypeBatterySystem)

	assert.True(s.T(), s.sut.IsCompatibleEntityType(entity))
}
