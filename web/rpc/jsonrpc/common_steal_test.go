package jsonrpc

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/komari-monitor/komari/pkg/rpc"
	v2 "github.com/komari-monitor/komari/protocol/v2"
	agent_runtime "github.com/komari-monitor/komari/web/agent"
)

func TestRecentStatusPreservesStealAvailability(t *testing.T) {
	const uuid = "recent-steal-availability"
	t.Cleanup(func() { agent_runtime.DeleteLatestReport(uuid) })
	base := time.Now().UTC().Add(-10 * time.Second)
	zero, positive := 0.0, 2.5
	for i, steal := range []*float64{nil, &zero, &positive, nil} {
		agent_runtime.RecordReport(v2.Report{UUID: uuid, UpdatedAt: base.Add(time.Duration(i) * time.Second),
			CPU: v2.CPUReport{Usage: 10, Steal: steal}})
	}
	result, rpcErr := getNodeRecentStatus(testAuditContext("192.0.2.45", "steal-admin"), &rpc.JsonRpcRequest{
		Version: rpc.RPC_VERSION, Method: "common:getNodeRecentStatus", Params: map[string]any{"uuid": uuid},
	})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Records) != 4 {
		t.Fatalf("records = %d, want 4", len(response.Records))
	}
	for i, want := range []any{nil, float64(0), 2.5, nil} {
		got, exists := response.Records[i]["cpu_steal"]
		if !exists || got != want {
			t.Errorf("record %d Steal = %v (exists %v), want %v", i, got, exists, want)
		}
	}
}
