package cce

import (
	"context"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/gjson"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/httphelper"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/schemas"
)

// @API CCE GET /api/v3.1/feature-gates
func DataSourceCCEFeatureGates() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceCCEFeatureGatesRead,

		Schema: map[string]*schema.Schema{
			"region": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: `Specifies the region in which to query the resource. If omitted, the provider-level region will be used.`,
			},
			"feature_gates": {
				Type:        schema.TypeMap,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: `The status of the feature gates, in key/value pairs.`,
			},
		},
	}
}

type FeatureGatesDSWrapper struct {
	*schemas.ResourceDataWrapper
	Config *config.Config
}

func newFeatureGatesDSWrapper(d *schema.ResourceData, meta interface{}) *FeatureGatesDSWrapper {
	return &FeatureGatesDSWrapper{
		ResourceDataWrapper: schemas.NewSchemaWrapper(d),
		Config:              meta.(*config.Config),
	}
}

func dataSourceCCEFeatureGatesRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	wrapper := newFeatureGatesDSWrapper(d, meta)
	featureGatesRst, err := wrapper.ShowFeatureGates()
	if err != nil {
		return diag.FromErr(err)
	}

	id, err := uuid.GenerateUUID()
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)

	err = wrapper.showFeatureGatesToSchema(featureGatesRst)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// @API CCE GET /api/v3.1/feature-gates
func (w *FeatureGatesDSWrapper) ShowFeatureGates() (*gjson.Result, error) {
	client, err := w.NewClient(w.Config, "cce")
	if err != nil {
		return nil, err
	}

	uri := "/api/v3.1/feature-gates"
	return httphelper.New(client).
		Method("GET").
		URI(uri).
		Request().
		Result()
}

func (w *FeatureGatesDSWrapper) showFeatureGatesToSchema(body *gjson.Result) error {
	d := w.ResourceData
	mErr := multierror.Append(nil,
		d.Set("region", w.Config.GetRegion(w.ResourceData)),
		d.Set("feature_gates", schemas.MapToStrMap(body.Get("spec"))),
	)
	return mErr.ErrorOrNil()
}
