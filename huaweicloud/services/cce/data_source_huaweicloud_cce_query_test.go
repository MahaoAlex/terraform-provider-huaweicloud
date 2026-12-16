package cce

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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

type mockResponse struct {
	status int
	body   string
}

func newMockCCEServer(t *testing.T, responses ...mockResponse) *httptest.Server {
	t.Helper()
	var (
		mu  sync.Mutex
		idx int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		resp := responses[idx]
		if idx < len(responses)-1 {
			idx++
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if resp.status != http.StatusOK {
			w.WriteHeader(resp.status)
		}
		_, _ = w.Write([]byte(resp.body))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestDataSourceCCEAvailabilityZonesRead(t *testing.T) {
	zonesBody := `[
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
	]`

	t.Run("locale omitted", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "/api/v2/availabilityZones", r.URL.Path)
			assert.False(t, r.URL.Query().Has("locale"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(zonesBody))
		}))
		defer server.Close()

		d := DataSourceCCEAvailabilityZones().TestResourceData()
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

		second := zones[1].(map[string]interface{})
		assert.Equal(t, "cn-north-4b", second["id"])
		assert.Equal(t, []interface{}{"cn-north-4-all", "cn-north-4-group"}, second["az_group_ids"])
	})

	t.Run("locale zh-cn and en-us", func(t *testing.T) {
		for _, locale := range []string{"zh-cn", "en-us"} {
			t.Run(locale, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					assert.Equal(t, http.MethodGet, r.Method)
					assert.Equal(t, "/api/v2/availabilityZones", r.URL.Path)
					assert.Equal(t, locale, r.URL.Query().Get("locale"))
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(zonesBody))
				}))
				defer server.Close()

				d := DataSourceCCEAvailabilityZones().TestResourceData()
				assert.NoError(t, d.Set("locale", locale))
				diags := dataSourceCCEAvailabilityZonesRead(context.Background(), d, newMockCCEClientConfig(server))
				if diags.HasError() {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				assert.Len(t, d.Get("availability_zones").([]interface{}), 2)
			})
		}
	})

	t.Run("legal empty response clears previous values", func(t *testing.T) {
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: zonesBody},
			mockResponse{status: http.StatusOK, body: `[]`},
		)
		d := DataSourceCCEAvailabilityZones().TestResourceData()
		cfg := newMockCCEClientConfig(server)

		diags := dataSourceCCEAvailabilityZonesRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Len(t, d.Get("availability_zones").([]interface{}), 2)

		diags = dataSourceCCEAvailabilityZonesRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("availability_zones").([]interface{}))
	})
}

func TestDataSourceCCEFeatureGatesRead(t *testing.T) {
	t.Run("false and missing keys", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "/api/v3.1/feature-gates", r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"kind": "Configuration",
				"apiVersion": "v3.1",
				"spec": {
					"enableBilling": true,
					"enableFoo": false,
					"unknownGate": "unknown"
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
		assert.Equal(t, "false", featureGates["enableFoo"])
		assert.Equal(t, "unknown", featureGates["unknownGate"])
		assert.NotContains(t, featureGates, "missingGate")
		assert.NotEmpty(t, d.Id())
	})

	t.Run("legal empty response clears previous values", func(t *testing.T) {
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: `{"spec": {"enableBilling": true, "enableFoo": false}}`},
			mockResponse{status: http.StatusOK, body: `{"spec": {}}`},
		)
		d := DataSourceCCEFeatureGates().TestResourceData()
		cfg := newMockCCEClientConfig(server)

		diags := dataSourceCCEFeatureGatesRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.NotEmpty(t, d.Get("feature_gates").(map[string]interface{}))

		diags = dataSourceCCEFeatureGatesRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("feature_gates").(map[string]interface{}))
	})
}

func TestDataSourceCCEPartitionsRead(t *testing.T) {
	t.Run("multiple partitions and container subnets", func(t *testing.T) {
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
					},
					{
						"kind": "Partition",
						"apiVersion": "v3",
						"metadata": {
							"name": "partition-b",
							"creationTimestamp": "2026-01-02 00:00:00 +0000 UTC"
						},
						"spec": {
							"hostNetwork": {"subnetID": "subnet-host-2"},
							"containerNetwork": [
								{"subnetID": "subnet-container-3"}
							],
							"publicBorderGroup": "zone-1",
							"category": "IES"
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
		if len(partitions) != 2 {
			t.Fatalf("expected 2 partitions, got %d", len(partitions))
		}
		first := partitions[0].(map[string]interface{})
		assert.Equal(t, "partition-a", first["name"])
		assert.Equal(t, "2026-01-01 00:00:00 +0000 UTC", first["creation_timestamp"])
		assert.Equal(t, "Default", first["category"])
		assert.Equal(t, "center", first["public_border_group"])
		assert.Equal(t, "subnet-host-1", first["partition_subnet_id"])
		assert.Equal(t, []interface{}{"subnet-container-1", "subnet-container-2"}, first["container_subnet_ids"])

		second := partitions[1].(map[string]interface{})
		assert.Equal(t, "partition-b", second["name"])
		assert.Equal(t, "IES", second["category"])
		assert.Equal(t, "zone-1", second["public_border_group"])
		assert.Equal(t, "subnet-host-2", second["partition_subnet_id"])
		assert.Equal(t, []interface{}{"subnet-container-3"}, second["container_subnet_ids"])
	})

	t.Run("empty items and legal empty response clears previous values", func(t *testing.T) {
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: `{"items":[{"metadata":{"name":"p1"},"spec":{"hostNetwork":{"subnetID":"s1"}}}]}`},
			mockResponse{status: http.StatusOK, body: `{"items":[]}`},
			mockResponse{status: http.StatusOK, body: `{}`},
		)
		d := DataSourceCCEPartitions().TestResourceData()
		assert.NoError(t, d.Set("cluster_id", "cluster-1"))
		cfg := newMockCCEClientConfig(server)

		diags := dataSourceCCEPartitionsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Len(t, d.Get("partitions").([]interface{}), 1)

		diags = dataSourceCCEPartitionsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("partitions").([]interface{}))

		diags = dataSourceCCEPartitionsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("partitions").([]interface{}))
	})
}

func TestDataSourceCCEClusterEndpointsRead(t *testing.T) {
	t.Run("private endpoint with empty public endpoint", func(t *testing.T) {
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
								"size": 10,
								"sharetype": "WHOLE"
							}
						},
						"IsDynamic": false
					}
				},
				"status": {
					"privateEndpoint": "https://192.168.3.238:5443",
					"publicEndpoint": ""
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
		assert.Equal(t, "", d.Get("public_endpoint"))
		assert.Equal(t, false, d.Get("is_dynamic"))
		bandwidth := firstClusterEndpointBandwidth(t, d)
		assert.Equal(t, 10, bandwidth["size"])
		assert.Equal(t, "WHOLE", bandwidth["sharetype"])
	})

	t.Run("private and public endpoints with dynamic bandwidth", func(t *testing.T) {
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
		bandwidth := firstClusterEndpointBandwidth(t, d)
		assert.Equal(t, 100, bandwidth["size"])
		assert.Equal(t, "PER", bandwidth["sharetype"])
	})

	t.Run("legal empty response clears previous values", func(t *testing.T) {
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: `{
				"spec":{"spec":{"eip":{"bandwidth":{"size":100,"sharetype":"PER"}},"IsDynamic":true}},
				"status":{"privateEndpoint":"https://192.168.3.238:5443","publicEndpoint":"https://1.2.3.4:5443"}
			}`},
			mockResponse{status: http.StatusOK, body: `{
				"spec":{"spec":{}},
				"status":{"privateEndpoint":"","publicEndpoint":""}
			}`},
		)
		d := DataSourceCCEClusterEndpoints().TestResourceData()
		assert.NoError(t, d.Set("cluster_id", "cluster-1"))
		cfg := newMockCCEClientConfig(server)

		diags := dataSourceCCEClusterEndpointsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.NotEmpty(t, d.Get("private_endpoint"))

		diags = dataSourceCCEClusterEndpointsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Equal(t, "", d.Get("private_endpoint"))
		assert.Equal(t, "", d.Get("public_endpoint"))
		assert.Equal(t, false, d.Get("is_dynamic"))
		assert.Empty(t, d.Get("eip").([]interface{}))
	})
}

func firstClusterEndpointBandwidth(t *testing.T, d *schema.ResourceData) map[string]interface{} {
	t.Helper()
	eips := d.Get("eip").([]interface{})
	if len(eips) != 1 {
		t.Fatalf("expected 1 eip block, got %d", len(eips))
	}
	bandwidths := eips[0].(map[string]interface{})["bandwidth"].([]interface{})
	if len(bandwidths) != 1 {
		t.Fatalf("expected 1 bandwidth block, got %d", len(bandwidths))
	}
	return bandwidths[0].(map[string]interface{})
}

func TestDataSourceCCEClusterNodeLabelsRead(t *testing.T) {
	t.Run("grouped by node pool with same key and multiple values", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "/api/v3/projects/test-project-id/clusters/cluster-1/labels", r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"kind": "Labels",
				"apiVersion": "v3",
				"spec": {
					"pool-b": {
						"zone": ["az2", "az3"],
						"key1": ["value3"]
					},
					"DefaultPool": {
						"zone": ["az1"],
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
		if len(defaultLabels) != 3 {
			t.Fatalf("expected 3 labels in default pool, got %d", len(defaultLabels))
		}
		assert.Equal(t, map[string]interface{}{
			"key":    "key1",
			"values": []interface{}{"value1"},
		}, defaultLabels[0])
		assert.Equal(t, map[string]interface{}{
			"key":    "key2",
			"values": []interface{}{"value1", "value2"},
		}, defaultLabels[1])
		assert.Equal(t, map[string]interface{}{
			"key":    "zone",
			"values": []interface{}{"az1"},
		}, defaultLabels[2])

		poolB := nodePoolLabels[1].(map[string]interface{})
		assert.Equal(t, "pool-b", poolB["node_pool_id"])
		poolBLabels := poolB["labels"].([]interface{})
		if len(poolBLabels) != 2 {
			t.Fatalf("expected 2 labels in pool-b, got %d", len(poolBLabels))
		}
		assert.Equal(t, map[string]interface{}{
			"key":    "key1",
			"values": []interface{}{"value3"},
		}, poolBLabels[0])
		assert.Equal(t, map[string]interface{}{
			"key":    "zone",
			"values": []interface{}{"az2", "az3"},
		}, poolBLabels[1])
	})

	t.Run("response order changes produce stable output", func(t *testing.T) {
		firstBody := `{
			"spec": {
				"pool-b": {
					"role": ["z", "a"]
				},
				"DefaultPool": {
					"role": ["z", "a", "a"],
					"zone": ["az2", "az1"]
				}
			}
		}`
		secondBody := `{
			"spec": {
				"DefaultPool": {
					"zone": ["az1", "az2"],
					"role": ["a", "z", "a"]
				},
				"pool-b": {
					"role": ["a", "z"]
				}
			}
		}`
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: firstBody},
			mockResponse{status: http.StatusOK, body: secondBody},
		)
		cfg := newMockCCEClientConfig(server)

		read := func() []interface{} {
			d := DataSourceCCEClusterNodeLabels().TestResourceData()
			assert.NoError(t, d.Set("cluster_id", "cluster-1"))
			diags := dataSourceCCEClusterNodeLabelsRead(context.Background(), d, cfg)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			return d.Get("node_pool_labels").([]interface{})
		}

		first := read()
		second := read()
		assert.Equal(t, first, second)

		if len(first) != 2 {
			t.Fatalf("expected 2 node pool label blocks, got %d", len(first))
		}
		defaultPool := first[0].(map[string]interface{})
		assert.Equal(t, "DefaultPool", defaultPool["node_pool_id"])
		defaultLabels := defaultPool["labels"].([]interface{})
		if len(defaultLabels) != 2 {
			t.Fatalf("expected 2 labels in default pool, got %d", len(defaultLabels))
		}
		assert.Equal(t, map[string]interface{}{
			"key":    "role",
			"values": []interface{}{"a", "a", "z"},
		}, defaultLabels[0])
		assert.Equal(t, map[string]interface{}{
			"key":    "zone",
			"values": []interface{}{"az1", "az2"},
		}, defaultLabels[1])

		poolB := first[1].(map[string]interface{})
		assert.Equal(t, "pool-b", poolB["node_pool_id"])
		poolBLabels := poolB["labels"].([]interface{})
		if len(poolBLabels) != 1 {
			t.Fatalf("expected 1 label in pool-b, got %d", len(poolBLabels))
		}
		assert.Equal(t, map[string]interface{}{
			"key":    "role",
			"values": []interface{}{"a", "z"},
		}, poolBLabels[0])
	})

	t.Run("empty spec and legal empty response clears previous values", func(t *testing.T) {
		server := newMockCCEServer(t,
			mockResponse{status: http.StatusOK, body: `{"spec":{"DefaultPool":{"key1":["value1"]}}}`},
			mockResponse{status: http.StatusOK, body: `{"spec":{}}`},
			mockResponse{status: http.StatusOK, body: `{}`},
		)
		d := DataSourceCCEClusterNodeLabels().TestResourceData()
		assert.NoError(t, d.Set("cluster_id", "cluster-1"))
		cfg := newMockCCEClientConfig(server)

		diags := dataSourceCCEClusterNodeLabelsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Len(t, d.Get("node_pool_labels").([]interface{}), 1)

		diags = dataSourceCCEClusterNodeLabelsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("node_pool_labels").([]interface{}))

		diags = dataSourceCCEClusterNodeLabelsRead(context.Background(), d, cfg)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Empty(t, d.Get("node_pool_labels").([]interface{}))
	})
}

func TestCCEQueryDataSourcesHTTPErrors(t *testing.T) {
	queryDataSources := []struct {
		name     string
		resource *schema.Resource
		setArgs  func(*schema.ResourceData)
		read     func(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics
	}{
		{
			name:     "feature gates",
			resource: DataSourceCCEFeatureGates(),
			read:     dataSourceCCEFeatureGatesRead,
		},
		{
			name:     "availability zones",
			resource: DataSourceCCEAvailabilityZones(),
			read:     dataSourceCCEAvailabilityZonesRead,
		},
		{
			name:     "partitions",
			resource: DataSourceCCEPartitions(),
			setArgs: func(d *schema.ResourceData) {
				assert.NoError(t, d.Set("cluster_id", "cluster-1"))
			},
			read: dataSourceCCEPartitionsRead,
		},
		{
			name:     "cluster endpoints",
			resource: DataSourceCCEClusterEndpoints(),
			setArgs: func(d *schema.ResourceData) {
				assert.NoError(t, d.Set("cluster_id", "cluster-1"))
			},
			read: dataSourceCCEClusterEndpointsRead,
		},
		{
			name:     "cluster node labels",
			resource: DataSourceCCEClusterNodeLabels(),
			setArgs: func(d *schema.ResourceData) {
				assert.NoError(t, d.Set("cluster_id", "cluster-1"))
			},
			read: dataSourceCCEClusterNodeLabelsRead,
		},
	}

	for _, ds := range queryDataSources {
		for _, status := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError} {
			t.Run(fmt.Sprintf("%s status %d", ds.name, status), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(status)
					_, _ = w.Write([]byte(`{"message": "request failed"}`))
				}))
				defer server.Close()

				d := ds.resource.TestResourceData()
				if ds.setArgs != nil {
					ds.setArgs(d)
				}
				diags := ds.read(context.Background(), d, newMockCCEClientConfig(server))
				assert.True(t, diags.HasError(), "expected error diagnostics for status %d", status)
			})
		}
	}
}
