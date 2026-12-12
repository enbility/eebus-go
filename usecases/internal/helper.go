package internal

import (
	"github.com/enbility/eebus-go/api"
	"github.com/enbility/ship-go/logging"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
)

func IsDeviceConnected(payload spineapi.EventPayload) bool {
	return payload.Device != nil &&
		payload.EventType == spineapi.EventTypeDeviceChange &&
		payload.ChangeType == spineapi.ElementChangeAdd
}

func IsDeviceDisconnected(payload spineapi.EventPayload) bool {
	return len(payload.Ski) > 0 &&
		payload.EventType == spineapi.EventTypeDeviceChange &&
		payload.ChangeType == spineapi.ElementChangeRemove
}

func IsEntityAdded(payload spineapi.EventPayload) bool {
	if payload.Entity != nil &&
		payload.EventType == spineapi.EventTypeEntityChange &&
		payload.ChangeType == spineapi.ElementChangeAdd {
		return true
	}

	return false
}

func IsEntityRemoved(payload spineapi.EventPayload) bool {
	if payload.Entity != nil &&
		payload.EventType == spineapi.EventTypeEntityChange &&
		payload.ChangeType == spineapi.ElementChangeRemove {
		return true
	}

	return false
}

func Deref(v *string) string {
	if v != nil {
		return string(*v)
	}
	return ""
}

// register resultCB to be invoked with the result of the write sent with msgCounter
func AddResultCallback(
	feature api.FeatureClientInterface,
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
	if err := feature.AddResponseCallback(*msgCounter, cb); err != nil {
		logging.Log().Debugf("Failed to add response callback for msgCounter %v: %v", *msgCounter, err)
	}
}
