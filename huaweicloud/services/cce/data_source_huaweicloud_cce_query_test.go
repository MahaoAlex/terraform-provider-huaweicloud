package cce

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chnsz/golangsdk"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"
)

func newMockCCEClientConfig(server *httptest.Server) *config.Config {
	return &config.Config{
		Region:    "cn-north-4",
		Endpoints: map[string]string{"cce": server.URL},
		HwClient: &golangsdk.ProviderClient{
			ProjectID:  "test-project-id",
			HTTPClient: *server.Client(),
		},
	}
}

func TestDataSourceCCEFeatureGatesRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v3.1/feature-gates", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"kind": "Configuration",
			"apiVersion": "v3.1",
			"spec": {
				"enableBilling": true,
				"enableExample": "example"
			}
		}`))
	}))
	defer server.Close()

	d := DataSourceCCEFeatureGates().TestResourceData()
	diags := dataSourceCCEFeatureGatesRead(context.Background(), d, newMockCCEClientConfig(server))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	featureGates, ok := d.Get("feature_gates").(map[string]interface{})
	if !ok {
		t.Fatalf("feature_gates is not a map: %#v", d.Get("feature_gates"))
	}
	assert.Equal(t, "true", featureGates["enableBilling"])
	assert.Equal(t, "example", featureGates["enableExample"])
	assert.NotEmpty(t, d.Id())
}

func TestDataSourceCCEAvailabilityZonesRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v2/availabilityZones", r.URL.Path)
		assert.Equal(t, "en-us", r.URL.Query().Get("locale"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{
				"id": "cn-north-4a",
				"name": "AZ1",
				"displayName": "AZ1",
				"azGroupIds": ["cn-north-4-all"],
				"publicBorderGroup": "center",
				"category": "Default",
				"alias": "az1"
			},
			{
				"id": "cn-north-4b",
				"name": "AZ2",
				"displayName": "AZ2",
				"azGroupIds": ["cn-north-4-all", "cn-north-4-group"],
				"publicBorderGroup": "center",
				"category": "Default",
				"alias": "az2"
			}
		]`))
	}))
	defer server.Close()

	d := DataSourceCCEAvailabilityZones().TestResourceData()
	assert.NoError(t, d.Set("locale", "en-us"))
	diags := dataSourceCCEAvailabilityZonesRead(context.Background(), d, newMockCCEClientConfig(server))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	zones := d.Get("availability_zones").([]interface{})
	if len(zones) != 2 {
		t.Fatalf("expected 2 availability zones, got %d", len(zones))
	}
	first := zones[0].(map[string]interface{})
	assert.Equal(t, "cn-north-4a", first["id"])
	assert.Equal(t, "AZ1", first["name"])
	assert.Equal(t, "AZ1", first["display_name"])
	assert.Equal(t, []interface{}{"cn-north-4-all"}, first["az_group_ids"])
	assert.Equal(t, "center", first["public_border_group"])
	assert.Equal(t, "Default", first["category"])
	assert.Equal(t, "az1", first["alias"])
}

func TestDataSourceCCEPartitionsRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v3/projects/test-project-id/clusters/cluster-1/partitions", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"kind": "List",
			"apiVersion": "v3",
			"items": [
				{
					"kind": "Partition",
					"apiVersion": "v3",
					"metadata": {
						"name": "partition-a",
						"creationTimestamp": "2026-01-01 00:00:00 +0000 UTC"
					},
					"spec": {
						"hostNetwork": {"subnetID": "subnet-host-1"},
						"containerNetwork": [
							{"subnetID": "subnet-container-1"},
							{"subnetID": "subnet-container-2"}
						],
						"publicBorderGroup": "center",
						"category": "Default"
					}
				}
			]
		}`))
	}))
	defer server.Close()

	d := DataSourceCCEPartitions().TestResourceData()
	assert.NoError(t, d.Set("cluster_id", "cluster-1"))
	diags := dataSourceCCEPartitionsRead(context.Background(), d, newMockCCEClientConfig(server))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	partitions := d.Get("partitions").([]interface{})
	if len(partitions) != 1 {
		t.Fatalf("expected 1 partition, got %d", len(partitions))
	}
	first := partitions[0].(map[string]interface{})
	assert.Equal(t, "partition-a", first["name"])
	assert.Equal(t, "2026-01-01 00:00:00 +0000 UTC", first["creation_timestamp"])
	assert.Equal(t, "Default", first["category"])
	assert.Equal(t, "center", first["public_border_group"])
	assert.Equal(t, "subnet-host-1", first["partition_subnet_id"])
	assert.Equal(t, []interface{}{"subnet-container-1", "subnet-container-2"}, first["container_subnet_ids"])
}

func TestDataSourceCCEClusterEndpointsRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v3/projects/test-project-id/clusters/cluster-1/openapi", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"metadata": {},
			"spec": {
				"spec": {
					"eip": {
						"bandwidth": {
							"size": 100,
							"sharetype": "PER"
						}
					},
					"IsDynamic": true
				}
			},
			"status": {
				"privateEndpoint": "https://192.168.3.238:5443",
				"publicEndpoint": "https://1.2.3.4:5443"
			}
		}`))
	}))
	defer server.Close()

	d := DataSourceCCEClusterEndpoints().TestResourceData()
	assert.NoError(t, d.Set("cluster_id", "cluster-1"))
	diags := dataSourceCCEClusterEndpointsRead(context.Background(), d, newMockCCEClientConfig(server))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	assert.Equal(t, "https://192.168.3.238:5443", d.Get("private_endpoint"))
	assert.Equal(t, "https://1.2.3.4:5443", d.Get("public_endpoint"))
	assert.Equal(t, true, d.Get("is_dynamic"))
	eips := d.Get("eip").([]interface{})
	if len(eips) != 1 {
		t.Fatalf("expected 1 eip block, got %d", len(eips))
	}
	bandwidths := eips[0].(map[string]interface{})["bandwidth"].([]interface{})
	if len(bandwidths) != 1 {
		t.Fatalf("expected 1 bandwidth block, got %d", len(bandwidths))
	}
	bandwidth := bandwidths[0].(map[string]interface{})
	assert.Equal(t, 100, bandwidth["size"])
	assert.Equal(t, "PER", bandwidth["sharetype"])
}

func TestDataSourceCCEClusterNodeLabelsRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v3/projects/test-project-id/clusters/cluster-1/labels", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"kind": "Labels",
			"apiVersion": "v3",
			"spec": {
				"pool-b": {
					"zone": ["az2"]
				},
				"DefaultPool": {
					"key2": ["value1", "value2"],
					"key1": ["value1"]
				}
			}
		}`))
	}))
	defer server.Close()

	d := DataSourceCCEClusterNodeLabels().TestResourceData()
	assert.NoError(t, d.Set("cluster_id", "cluster-1"))
	diags := dataSourceCCEClusterNodeLabelsRead(context.Background(), d, newMockCCEClientConfig(server))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	nodePoolLabels := d.Get("node_pool_labels").([]interface{})
	if len(nodePoolLabels) != 2 {
		t.Fatalf("expected 2 node pool label blocks, got %d", len(nodePoolLabels))
	}

	defaultPool := nodePoolLabels[0].(map[string]interface{})
	assert.Equal(t, "DefaultPool", defaultPool["node_pool_id"])
	defaultLabels := defaultPool["labels"].([]interface{})
	if len(defaultLabels) != 2 {
		t.Fatalf("expected 2 labels in default pool, got %d", len(defaultLabels))
	}
	assert.Equal(t, map[string]interface{}{
		"key":    "key1",
		"values": []interface{}{"value1"},
	}, defaultLabels[0])
	assert.Equal(t, map[string]interface{}{
		"key":    "key2",
		"values": []interface{}{"value1", "value2"},
	}, defaultLabels[1])

	poolB := nodePoolLabels[1].(map[string]interface{})
	assert.Equal(t, "pool-b", poolB["node_pool_id"])
	poolBLabels := poolB["labels"].([]interface{})
	if len(poolBLabels) != 1 {
		t.Fatalf("expected 1 label in pool-b, got %d", len(poolBLabels))
	}
	assert.Equal(t, "zone", poolBLabels[0].(map[string]interface{})["key"])
	assert.Equal(t, []interface{}{"az2"}, poolBLabels[0].(map[string]interface{})["values"])
}
