package usecase

import (
	"sync"
	"testing"

	"github.com/enbility/eebus-go/api"
)

// RemoteEntitiesScenarios returns the internal slice; a removal shifts its
// elements in place while a caller iterates the returned value.
func TestRemoteEntitiesScenariosSharesBackingArray(t *testing.T) {
	u := &UseCaseBase{}
	for i := 0; i < 3; i++ {
		u.availableEntityScenarios = append(u.availableEntityScenarios,
			api.RemoteEntityScenarios{Scenarios: []uint{uint(i)}})
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			for _, item := range u.RemoteEntitiesScenarios() {
				_ = item.Scenarios
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			u.removeEntityIndexFromAvailableEntityScenarios(0)
			u.mux.Lock()
			u.availableEntityScenarios = append(u.availableEntityScenarios,
				api.RemoteEntityScenarios{Scenarios: []uint{uint(i)}})
			u.mux.Unlock()
		}
	}()
	wg.Wait()
}
