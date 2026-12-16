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

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/openapi
func DataSourceCCEClusterEndpoints() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceCCEClusterEndpointsRead,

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
			"private_endpoint": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: `The private access address of the cluster. For an HA cluster, it is the VIP.`,
			},
			"public_endpoint": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: `The public access address of the cluster.`,
			},
			"is_dynamic": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: `Whether the EIP is dynamically created.`,
			},
			"eip": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: `The EIP information of the cluster.`,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bandwidth": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: `The bandwidth information of the EIP.`,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"size": {
										Type:        schema.TypeInt,
										Computed:    true,
										Description: `The bandwidth size of the EIP.`,
									},
									"sharetype": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: `The bandwidth type of the EIP.`,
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

type ClusterEndpointsDSWrapper struct {
	*schemas.ResourceDataWrapper
	Config *config.Config
}

func newClusterEndpointsDSWrapper(d *schema.ResourceData, meta interface{}) *ClusterEndpointsDSWrapper {
	return &ClusterEndpointsDSWrapper{
		ResourceDataWrapper: schemas.NewSchemaWrapper(d),
		Config:              meta.(*config.Config),
	}
}

func dataSourceCCEClusterEndpointsRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	wrapper := newClusterEndpointsDSWrapper(d, meta)
	clusterEndpointsRst, err := wrapper.ShowClusterEndpoints()
	if err != nil {
		return diag.FromErr(err)
	}

	id, err := uuid.GenerateUUID()
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)

	err = wrapper.showClusterEndpointsToSchema(clusterEndpointsRst)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/openapi
func (w *ClusterEndpointsDSWrapper) ShowClusterEndpoints() (*gjson.Result, error) {
	client, err := w.NewClient(w.Config, "cce")
	if err != nil {
		return nil, err
	}

	uri := "/api/v3/projects/{project_id}/clusters/{cluster_id}/openapi"
	uri = strings.ReplaceAll(uri, "{cluster_id}", w.Get("cluster_id").(string))
	return httphelper.New(client).
		Method("GET").
		URI(uri).
		Request().
		Result()
}

func (w *ClusterEndpointsDSWrapper) showClusterEndpointsToSchema(body *gjson.Result) error {
	d := w.ResourceData
	mErr := multierror.Append(nil,
		d.Set("region", w.Config.GetRegion(w.ResourceData)),
		d.Set("private_endpoint", body.Get("status.privateEndpoint").String()),
		d.Set("public_endpoint", body.Get("status.publicEndpoint").String()),
		d.Set("is_dynamic", body.Get("spec.spec.IsDynamic").Bool()),
		d.Set("eip", schemas.ObjectToList(body.Get("spec.spec.eip"),
			func(eip gjson.Result) any {
				return map[string]any{
					"bandwidth": schemas.ObjectToList(eip.Get("bandwidth"),
						func(bandwidth gjson.Result) any {
							return map[string]any{
								"size":      bandwidth.Get("size").Int(),
								"sharetype": bandwidth.Get("sharetype").String(),
							}
						},
					),
				}
			},
		)),
	)
	return mErr.ErrorOrNil()
}
