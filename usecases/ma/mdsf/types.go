package mdsf

import "github.com/enbility/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case
	//
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-mdsf-UseCaseSupportUpdate"

	// DHW system function data updated, including the overrun active flag
	//
	// Use `CurrentOperationMode` or `IsOverrunActive` to get the current data
	//
	// Use Case MDSF, Scenarios 1 and 2
	DataUpdateOperationMode api.EventType = "ma-mdsf-DataUpdateOperationMode"

	// DHW overrun data updated
	//
	// Use `OverrunStatus` to get the current data
	//
	// Use Case MDSF, Scenario 2
	DataUpdateOverrun api.EventType = "ma-mdsf-DataUpdateOverrun"
)
