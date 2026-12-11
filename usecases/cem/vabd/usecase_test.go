package vabd

import (
	"github.com/enbility/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemVABDSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemVABDSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}

func (s *CemVABDSuite) Test_UseCaseVersion() {
	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)
	assert.Len(s.T(), data.UseCaseInformation, 1)
	assert.Len(s.T(), data.UseCaseInformation[0].UseCaseSupport, 1)
	assert.Equal(s.T(), model.SpecificationVersionType("1.0.0"), *data.UseCaseInformation[0].UseCaseSupport[0].UseCaseVersion)
}
