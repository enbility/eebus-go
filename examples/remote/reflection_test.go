package main

import (
	"encoding/json"
	"errors"
	"testing"

	"golang.org/x/exp/jsonrpc2"
)

func TestDynamicReceiverProxyInvalidParams(t *testing.T) {
	for _, params := range []string{`[]`, `[{}]`} {
		if _, err := (dynamicReceiverProxy{}).Call(nil, "Foo", json.RawMessage(params)); !errors.Is(err, jsonrpc2.ErrInvalidParams) {
			t.Errorf("%s: expected ErrInvalidParams, got %v", params, err)
		}
	}
}
