package internal

import (
	"sync"
	"time"

	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
)

// WriteApprovalTimeout after which spine rejects a write that was not approved
// shortcut: mirrors spine's default as spine has no getter; read it from spine once one exists
var WriteApprovalTimeout = 10 * time.Second

// ExpirePendingWrite removes msg from pending once spine has rejected it for not being approved in time
func ExpirePendingWrite(mux *sync.Mutex, pending map[model.MsgCounterType]*spineapi.Message, msg *spineapi.Message) {
	counter := *msg.RequestHeader.MsgCounter

	time.AfterFunc(WriteApprovalTimeout, func() {
		mux.Lock()
		defer mux.Unlock()

		if pending[counter] == msg {
			delete(pending, counter)
		}
	})
}
