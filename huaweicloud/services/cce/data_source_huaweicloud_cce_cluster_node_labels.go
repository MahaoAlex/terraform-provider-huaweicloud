package cce

import (
	"context"
	"sort"
	"strings"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/gjson"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/httphelper"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/schemas"
)

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/labels
func DataSourceCCEClusterNodeLabels() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceCCEClusterNodeLabelsRead,

		Schema: map[string]*schema.Schema{
			"region": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: `Specifies the region in which to query the resource. If omitted, the provider-level region will be used.`,
			},
			"cluster_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: `Specifies the ID of the CCE cluster.`,
			},
			"node_pool_labels": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: `The list of node labels in the cluster, grouped by node pool.`,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"node_pool_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The ID of the node pool. The default node pool is **DefaultPool**.`,
						},
						"labels": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: `The labels of the node pool.`,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: `The key of the label.`,
									},
									"values": {
										Type:        schema.TypeList,
										Computed:    true,
										Elem:        &schema.Schema{Type: schema.TypeString},
										Description: `The values of the label, sorted in ascending order.`,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

type ClusterNodeLabelsDSWrapper struct {
	*schemas.ResourceDataWrapper
	Config *config.Config
}

func newClusterNodeLabelsDSWrapper(d *schema.ResourceData, meta interface{}) *ClusterNodeLabelsDSWrapper {
	return &ClusterNodeLabelsDSWrapper{
		ResourceDataWrapper: schemas.NewSchemaWrapper(d),
		Config:              meta.(*config.Config),
	}
}

func dataSourceCCEClusterNodeLabelsRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	wrapper := newClusterNodeLabelsDSWrapper(d, meta)
	clusterNodeLabelsRst, err := wrapper.GetLabels()
	if err != nil {
		return diag.FromErr(err)
	}

	id, err := uuid.GenerateUUID()
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)

	err = wrapper.getLabelsToSchema(clusterNodeLabelsRst)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/labels
func (w *ClusterNodeLabelsDSWrapper) GetLabels() (*gjson.Result, error) {
	client, err := w.NewClient(w.Config, "cce")
	if err != nil {
		return nil, err
	}

	uri := "/api/v3/projects/{project_id}/clusters/{cluster_id}/labels"
	uri = strings.ReplaceAll(uri, "{cluster_id}", w.Get("cluster_id").(string))
	return httphelper.New(client).
		Method("GET").
		URI(uri).
		Request().
		Result()
}

func (w *ClusterNodeLabelsDSWrapper) getLabelsToSchema(body *gjson.Result) error {
	d := w.ResourceData
	mErr := multierror.Append(nil,
		d.Set("region", w.Config.GetRegion(w.ResourceData)),
		d.Set("node_pool_labels", flattenClusterNodeLabels(body.Get("spec"))),
	)
	return mErr.ErrorOrNil()
}

func flattenClusterNodeLabels(spec gjson.Result) []interface{} {
	if !spec.IsObject() {
		return nil
	}

	pools := spec.Map()
	nodePoolIDs := make([]string, 0, len(pools))
	for nodePoolID := range pools {
		nodePoolIDs = append(nodePoolIDs, nodePoolID)
	}
	sort.Strings(nodePoolIDs)

	result := make([]interface{}, 0, len(nodePoolIDs))
	for _, nodePoolID := range nodePoolIDs {
		labelMap := pools[nodePoolID].Map()
		labelKeys := make([]string, 0, len(labelMap))
		for key := range labelMap {
			labelKeys = append(labelKeys, key)
		}
		sort.Strings(labelKeys)

		labels := make([]interface{}, 0, len(labelKeys))
		for _, key := range labelKeys {
			values := make([]string, 0, len(labelMap[key].Array()))
			for _, value := range labelMap[key].Array() {
				values = append(values, value.String())
			}
			sort.Strings(values)
			labels = append(labels, map[string]any{
				"key":    key,
				"values": values,
			})
		}

		result = append(result, map[string]any{
			"node_pool_id": nodePoolID,
			"labels":       labels,
		})
	}
	return result
}
