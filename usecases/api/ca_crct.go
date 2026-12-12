package api

import (
	"github.com/enbility/eebus-go/api"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
)

// Actor: Configuration Appliance
// UseCase: Configuration of Room Cooling Temperature
type CaCRCTInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the current room cooling temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	Setpoints(entity spineapi.EntityRemoteInterface) ([]Setpoint, error)

	// return the constraints for the room cooling temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	SetpointConstraints(entity spineapi.EntityRemoteInterface) ([]SetpointConstraints, error)

	// write the room cooling temperature setpoint for a cooling operation mode
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//   - mode: the cooling operation mode the setpoint is used for (on, off or eco)
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the HVAC room
	//
	// possible errors:
	//   - ErrNotSupported if the setpoint is not changeable or the mode is auto
	//   - ErrDataNotAvailable if the required data is not (yet) available
	//   - ErrDataInvalid if the value is outside the announced setpoint range
	//   - and others
	WriteSetpoint(
		entity spineapi.EntityRemoteInterface,
		mode HvacOperationModeType,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// write the room cooling temperature setpoint by setpoint id, e.g. for a setpoint only used by the auto mode
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//   - id: the setpoint id as returned by Setpoints
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the HVAC room
	//
	// possible errors:
	//   - ErrNotSupported if the setpoint is not changeable
	//   - ErrDataNotAvailable if the setpoint is not related to the cooling system function or the required data is not (yet) available
	//   - ErrDataInvalid if the value is outside the announced setpoint range
	//   - and others
	WriteSetpointForId(
		entity spineapi.EntityRemoteInterface,
		id uint,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)
}
