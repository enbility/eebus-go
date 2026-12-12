package crct

import (
	"slices"

	"github.com/enbility/eebus-go/api"
	"github.com/enbility/eebus-go/features/client"
	ucapi "github.com/enbility/eebus-go/usecases/api"
	"github.com/enbility/ship-go/logging"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
)

// Scenario 1

// return the current room cooling temperature setpoints of the HVAC room entity in degC,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *CRCT) Setpoints(entity spineapi.EntityRemoteInterface) ([]ucapi.Setpoint, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	setpoints := make([]ucapi.Setpoint, 0)
	for _, id := range setpointIds {
		data, err := sp.GetSetpointForId(id)
		if err != nil {
			continue
		}

		unit, err := setpointUnit(sp, id)
		if err != nil {
			continue
		}

		setpoint := ucapi.Setpoint{
			Id: uint(id),
			// if absent, the setpoint is active and changeable
			IsActive:       data.IsSetpointActive == nil || *data.IsSetpointActive,
			IsChangeable:   data.IsSetpointChangeable == nil || *data.IsSetpointChangeable,
			OperationModes: e.operationModesForSetpoint(entity, id),
		}
		if data.Value != nil {
			setpoint.Value, _ = convertTemperature(data.Value.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.ValueMin != nil {
			setpoint.MinValue, _ = convertTemperature(data.ValueMin.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.ValueMax != nil {
			setpoint.MaxValue, _ = convertTemperature(data.ValueMax.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}

		setpoints = append(setpoints, setpoint)
	}

	if len(setpoints) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return setpoints, nil
}

// return the constraints for the room cooling temperature setpoints in degC,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *CRCT) SetpointConstraints(entity spineapi.EntityRemoteInterface) ([]ucapi.SetpointConstraints, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	constraints := make([]ucapi.SetpointConstraints, 0)
	for _, id := range setpointIds {
		data, err := sp.GetSetpointConstraintsForId(id)
		if err != nil {
			continue
		}

		unit, err := setpointUnit(sp, id)
		if err != nil {
			continue
		}

		constraint := ucapi.SetpointConstraints{
			Id: uint(id),
		}
		if data.SetpointRangeMin != nil {
			constraint.MinValue, _ = convertTemperature(data.SetpointRangeMin.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.SetpointRangeMax != nil {
			constraint.MaxValue, _ = convertTemperature(data.SetpointRangeMax.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.SetpointStepSize != nil {
			constraint.StepSize = temperatureStepToCelsius(data.SetpointStepSize.GetValue(), unit)
		}

		constraints = append(constraints, constraint)
	}

	if len(constraints) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return constraints, nil
}

// write the room cooling temperature setpoint in degree Celsius for a cooling
// operation mode (on, off or eco), returns ErrNotSupported if it is not changeable.
//
// The returned message counter and the resultCB let the caller observe the
// device result: a non-zero ResultData.ErrorNumber signals a rejected write.
func (e *CRCT) WriteSetpoint(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.HvacOperationModeType,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	// the setpoints of the "auto" mode are controlled by a timetable of the device
	if mode == ucapi.HvacOperationModeTypeAuto {
		return nil, api.ErrNotSupported
	}

	setpointId, err := e.setpointIdForMode(entity, mode)
	if err != nil {
		return nil, err
	}

	return e.writeSetpoint(entity, setpointId, degC, resultCB)
}

// write the room cooling temperature setpoint in degree Celsius by setpoint id,
// e.g. for a setpoint only used by the auto mode
func (e *CRCT) WriteSetpointForId(
	entity spineapi.EntityRemoteInterface,
	id uint,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	setpointId := model.SetpointIdType(id)
	if !slices.Contains(setpointIds, setpointId) {
		return nil, api.ErrDataNotAvailable
	}

	return e.writeSetpoint(entity, setpointId, degC, resultCB)
}

func (e *CRCT) writeSetpoint(
	entity spineapi.EntityRemoteInterface,
	setpointId model.SetpointIdType,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	if data, err := sp.GetSetpointForId(setpointId); err == nil &&
		data.IsSetpointChangeable != nil && !*data.IsSetpointChangeable {
		return nil, api.ErrNotSupported
	}

	unit, err := setpointUnit(sp, setpointId)
	if err != nil {
		return nil, err
	}

	value, err := convertTemperature(degC, model.UnitOfMeasurementTypedegC, unit)
	if err != nil {
		return nil, err
	}

	if c, err := sp.GetSetpointConstraintsForId(setpointId); err == nil &&
		(c.SetpointRangeMin != nil && value < c.SetpointRangeMin.GetValue() ||
			c.SetpointRangeMax != nil && value > c.SetpointRangeMax.GetValue()) {
		return nil, api.ErrDataInvalid
	}

	data := []model.SetpointDataType{
		{
			SetpointId: util.Ptr(setpointId),
			Value:      model.NewScaledNumberType(value),
		},
	}

	msgCounter, err := sp.WriteSetpointListData(data)
	registerResultCallback(sp, msgCounter, resultCB)

	return msgCounter, err
}

// register a response callback that surfaces the device result of a write to
// the caller, so a non-zero ResultData.ErrorNumber can be treated as a rejection
func registerResultCallback(
	sp *client.Setpoint,
	msgCounter *model.MsgCounterType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) {
	if resultCB == nil || msgCounter == nil {
		return
	}

	cb := func(msg spineapi.ResponseMessage) {
		if response, ok := msg.Data.(*model.ResultDataType); ok {
			resultCB(*response, *msgCounter)
		}
	}
	if err := sp.AddResponseCallback(*msgCounter, cb); err != nil {
		logging.Log().Debugf("failed to add response callback for msgCounter %v: %v", *msgCounter, err)
	}
}

// return the ids of the setpoints related to the cooling system function
func (e *CRCT) setpointIds(entity spineapi.EntityRemoteInterface) ([]model.SetpointIdType, error) {
	relations, err := e.setpointRelations(entity)
	if err != nil {
		return nil, err
	}

	// a setpoint may be related to several operation modes, list it once
	var ids []model.SetpointIdType
	for _, relation := range relations {
		for _, id := range relation.SetpointId {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}

	if len(ids) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return ids, nil
}

// return the id of the setpoint related to the given cooling operation mode
func (e *CRCT) setpointIdForMode(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.HvacOperationModeType,
) (model.SetpointIdType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	modeFilter := model.HvacOperationModeDescriptionDataType{
		OperationModeType: util.Ptr(model.HvacOperationModeTypeType(mode)),
	}
	modeDescriptions, err := hvac.GetHvacOperationModeDescriptionsForFilter(modeFilter)
	if err != nil {
		return 0, api.ErrDataNotAvailable
	}

	relations, err := e.setpointRelations(entity)
	if err != nil {
		return 0, err
	}

	// several operation modes may share a type, e.g. across system functions
	for _, desc := range modeDescriptions {
		for _, relation := range relations {
			if desc.OperationModeId != nil && relation.OperationModeId != nil &&
				*relation.OperationModeId == *desc.OperationModeId &&
				len(relation.SetpointId) == 1 {
				return relation.SetpointId[0], nil
			}
		}
	}

	return 0, api.ErrDataNotAvailable
}

// return the types of the operation modes related to the given setpoint
func (e *CRCT) operationModesForSetpoint(
	entity spineapi.EntityRemoteInterface,
	id model.SetpointIdType,
) []ucapi.HvacOperationModeType {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil
	}

	relations, err := e.setpointRelations(entity)
	if err != nil {
		return nil
	}

	var modes []ucapi.HvacOperationModeType
	for _, relation := range relations {
		if relation.OperationModeId == nil || !slices.Contains(relation.SetpointId, id) {
			continue
		}

		filter := model.HvacOperationModeDescriptionDataType{
			OperationModeId: relation.OperationModeId,
		}
		descs, err := hvac.GetHvacOperationModeDescriptionsForFilter(filter)
		if err != nil || len(descs) == 0 || descs[0].OperationModeType == nil {
			continue
		}

		modes = append(modes, ucapi.HvacOperationModeType(*descs[0].OperationModeType))
	}

	return modes
}

// return the setpoint relations of the cooling system function
func (e *CRCT) setpointRelations(
	entity spineapi.EntityRemoteInterface,
) ([]model.HvacSystemFunctionSetpointRelationDataType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	descFilter := model.HvacSystemFunctionDescriptionDataType{
		SystemFunctionType: util.Ptr(model.HvacSystemFunctionTypeTypeCooling),
	}
	descriptions, err := hvac.GetHvacSystemFunctionDescriptionsForFilter(descFilter)
	// fail closed on an ambiguous result so the wrong system function is never controlled
	if err != nil || len(descriptions) != 1 || descriptions[0].SystemFunctionId == nil {
		return nil, api.ErrDataNotAvailable
	}

	relationFilter := model.HvacSystemFunctionSetpointRelationDataType{
		SystemFunctionId: descriptions[0].SystemFunctionId,
	}

	return hvac.GetHvacSystemFunctionSetpointRelationsForFilter(relationFilter)
}

// return the announced unit of a setpoint, one of degC, degF or K
func setpointUnit(sp *client.Setpoint, id model.SetpointIdType) (model.UnitOfMeasurementType, error) {
	desc, err := sp.GetSetpointDescriptionForId(id)
	if err != nil || desc.Unit == nil {
		return "", api.ErrDataNotAvailable
	}

	switch *desc.Unit {
	case model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypedegF, model.UnitOfMeasurementTypeK:
		return *desc.Unit, nil
	default:
		return "", api.ErrDataInvalid
	}
}

// convertTemperature converts a temperature value between degC, degF and K
func convertTemperature(value float64, from, to model.UnitOfMeasurementType) (float64, error) {
	var celsius float64
	switch from {
	case model.UnitOfMeasurementTypedegC:
		celsius = value
	case model.UnitOfMeasurementTypedegF:
		celsius = (value - 32) * 5 / 9
	case model.UnitOfMeasurementTypeK:
		celsius = value - 273.15
	default:
		return 0, api.ErrNotSupported
	}

	switch to {
	case model.UnitOfMeasurementTypedegC:
		return celsius, nil
	case model.UnitOfMeasurementTypedegF:
		return celsius*9/5 + 32, nil
	case model.UnitOfMeasurementTypeK:
		return celsius + 273.15, nil
	default:
		return 0, api.ErrNotSupported
	}
}

// temperatureStepToCelsius converts a temperature difference to degC
func temperatureStepToCelsius(step float64, unit model.UnitOfMeasurementType) float64 {
	if unit == model.UnitOfMeasurementTypedegF {
		return step * 5 / 9
	}
	return step
}
