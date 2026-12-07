package evsecc

import (
	"github.com/enbility/eebus-go/features/client"
	"github.com/enbility/eebus-go/usecases/internal"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
)

// handle SPINE events
func (e *EVSECC) HandleEvent(payload spineapi.EventPayload) {
	// only about events from an EVSE entity or device changes for this remote device

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityRemoved(payload) {
		e.evseDisconnected(payload)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	// In EVSECC, scenario 1 is optional so we check for scenario 2 which is mandatory
	if !e.IsScenarioAvailableAtEntity(payload.Entity, 2) {
		return
	}

	switch payload.Data.(type) {
	case *model.DeviceClassificationManufacturerDataType:
		e.evseManufacturerDataUpdate(payload)

	case *model.DeviceDiagnosisStateDataType:
		e.evseStateUpdate(payload)
	}
}

// an EVSE was connected
func (e *EVSECC) evseConnected(entity spineapi.EntityRemoteInterface) {
	if evseDeviceClassification, err := client.NewDeviceClassification(e.LocalEntity, entity); err == nil {
		_, _ = evseDeviceClassification.RequestManufacturerDetails()
	}

	if evseDeviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity); err == nil {
		_, _ = evseDeviceDiagnosis.RequestState()
	}

	if e.EventCB != nil {
		e.EventCB(entity.Device().Ski(), entity.Device(), entity, EvseConnected)
	}
}

// an EVSE was disconnected
func (e *EVSECC) evseDisconnected(payload spineapi.EventPayload) {
	if e.EventCB != nil {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, EvseDisconnected)
	}
}

// the manufacturer Data of an EVSE was updated
func (e *EVSECC) evseManufacturerDataUpdate(payload spineapi.EventPayload) {
	if evDeviceClassification, err := client.NewDeviceClassification(e.LocalEntity, payload.Entity); err == nil {
		if _, err := evDeviceClassification.GetManufacturerDetails(); err == nil && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateManufacturerData)
		}
	}
}

// the operating State of an EVSE was updated
func (e *EVSECC) evseStateUpdate(payload spineapi.EventPayload) {
	if evDeviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, payload.Entity); err == nil {
		if _, err := evDeviceDiagnosis.GetState(); err == nil && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateOperatingState)
		}
	}
}
