package relay

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func TestBackgroundTaskHasBillingExpr(t *testing.T) {
	if backgroundTaskHasBillingExpr(nil) {
		t.Fatal("nil task must return false")
	}
	task := &model.Task{}
	if backgroundTaskHasBillingExpr(task) {
		t.Fatal("task without billing context must return false")
	}
	task.PrivateData.BillingContext = &model.TaskBillingContext{BillingExpr: `tier("fixed", 16438)`}
	if !backgroundTaskHasBillingExpr(task) {
		t.Fatal("task with frozen BillingExpr must return true")
	}
	task.PrivateData.BillingContext.BillingExpr = "  "
	if backgroundTaskHasBillingExpr(task) {
		t.Fatal("blank BillingExpr must return false")
	}
}

func TestBackgroundLayerDecomposition(t *testing.T) {
	if backgroundLayerDecomposition(nil) {
		t.Fatal("nil info")
	}
	info := &relaycommon.RelayInfo{
		TaskRelayInfo: &relaycommon.TaskRelayInfo{},
	}
	info.BackgroundTaskReq = &relaycommon.TaskSubmitReq{
		Metadata: map[string]interface{}{"layer_decomposition": true},
	}
	if !backgroundLayerDecomposition(info) {
		t.Fatal("metadata layer_decomposition=true should be detected")
	}

	info2 := &relaycommon.RelayInfo{
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{},
		UserRequestBody: []byte(`{"extra_fields":{"layer_decomposition":true}}`),
	}
	if !backgroundLayerDecomposition(info2) {
		t.Fatal("user request extra_fields.layer_decomposition=true should be detected")
	}

	info3 := &relaycommon.RelayInfo{
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{},
		UserRequestBody: []byte(`{"prompt":"cat"}`),
	}
	if backgroundLayerDecomposition(info3) {
		t.Fatal("normal generation must not be marked as layer decomposition")
	}
}
