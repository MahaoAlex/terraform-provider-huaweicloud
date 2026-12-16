package cce

import (
	"context"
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

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/partitions
func DataSourceCCEPartitions() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceCCEPartitionsRead,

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
			"partitions": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: `The list of partitions in the CCE cluster.`,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The name of the partition.`,
						},
						"creation_timestamp": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The creation timestamp of the partition.`,
						},
						"category": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The category of the partition.`,
						},
						"public_border_group": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The public border group of the partition.`,
						},
						"partition_subnet_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The subnet ID of the partition host network.`,
						},
						"container_subnet_ids": {
							Type:        schema.TypeList,
							Computed:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: `The subnet IDs of the partition container network.`,
						},
					},
				},
			},
		},
	}
}

type PartitionsDSWrapper struct {
	*schemas.ResourceDataWrapper
	Config *config.Config
}

func newPartitionsDSWrapper(d *schema.ResourceData, meta interface{}) *PartitionsDSWrapper {
	return &PartitionsDSWrapper{
		ResourceDataWrapper: schemas.NewSchemaWrapper(d),
		Config:              meta.(*config.Config),
	}
}

func dataSourceCCEPartitionsRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	wrapper := newPartitionsDSWrapper(d, meta)
	partitionsRst, err := wrapper.ListPartitions()
	if err != nil {
		return diag.FromErr(err)
	}

	id, err := uuid.GenerateUUID()
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)

	err = wrapper.listPartitionsToSchema(partitionsRst)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/partitions
func (w *PartitionsDSWrapper) ListPartitions() (*gjson.Result, error) {
	client, err := w.NewClient(w.Config, "cce")
	if err != nil {
		return nil, err
	}

	uri := "/api/v3/projects/{project_id}/clusters/{cluster_id}/partitions"
	uri = strings.ReplaceAll(uri, "{cluster_id}", w.Get("cluster_id").(string))
	return httphelper.New(client).
		Method("GET").
		URI(uri).
		Request().
		Result()
}

func (w *PartitionsDSWrapper) listPartitionsToSchema(body *gjson.Result) error {
	d := w.ResourceData
	mErr := multierror.Append(nil,
		d.Set("region", w.Config.GetRegion(w.ResourceData)),
		d.Set("partitions", schemas.SliceToList(body.Get("items"),
			func(partition gjson.Result) any {
				return map[string]any{
					"name":                 partition.Get("metadata.name").Value(),
					"creation_timestamp":   partition.Get("metadata.creationTimestamp").Value(),
					"category":             partition.Get("spec.category").Value(),
					"public_border_group":  partition.Get("spec.publicBorderGroup").Value(),
					"partition_subnet_id":  partition.Get("spec.hostNetwork.subnetID").Value(),
					"container_subnet_ids": flattenPartitionContainerSubnetIDs(partition.Get("spec.containerNetwork")),
				}
			},
		)),
	)
	return mErr.ErrorOrNil()
}

func flattenPartitionContainerSubnetIDs(networks gjson.Result) []string {
	result := make([]string, 0)
	for _, network := range networks.Array() {
		result = append(result, network.Get("subnetID").String())
	}
	return result
}
