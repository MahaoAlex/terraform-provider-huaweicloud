package cce

import (
	"context"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tidwall/gjson"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/httphelper"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/helper/schemas"
)

// @API CCE GET /api/v2/availabilityZones
func DataSourceCCEAvailabilityZones() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceCCEAvailabilityZonesRead,

		Schema: map[string]*schema.Schema{
			"region": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: `Specifies the region in which to query the resource. If omitted, the provider-level region will be used.`,
			},
			"locale": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"zh-cn", "en-us"}, false),
				Description:  `Specifies the locale used to display the availability zone names. Valid values are **zh-cn** and **en-us**.`,
			},
			"availability_zones": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: `The list of availability zones.`,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The ID of the availability zone.`,
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The name of the availability zone.`,
						},
						"display_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The display name of the availability zone.`,
						},
						"az_group_ids": {
							Type:        schema.TypeList,
							Computed:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: `The IDs of the availability zone groups to which the availability zone belongs.`,
						},
						"public_border_group": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The public border group of the availability zone.`,
						},
						"category": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The category of the availability zone.`,
						},
						"alias": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: `The alias of the availability zone.`,
						},
					},
				},
			},
		},
	}
}

type AvailabilityZonesDSWrapper struct {
	*schemas.ResourceDataWrapper
	Config *config.Config
}

func newAvailabilityZonesDSWrapper(d *schema.ResourceData, meta interface{}) *AvailabilityZonesDSWrapper {
	return &AvailabilityZonesDSWrapper{
		ResourceDataWrapper: schemas.NewSchemaWrapper(d),
		Config:              meta.(*config.Config),
	}
}

func dataSourceCCEAvailabilityZonesRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	wrapper := newAvailabilityZonesDSWrapper(d, meta)
	availabilityZonesRst, err := wrapper.GetAvailabilityZones()
	if err != nil {
		return diag.FromErr(err)
	}

	id, err := uuid.GenerateUUID()
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)

	err = wrapper.getAvailabilityZonesToSchema(availabilityZonesRst)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// @API CCE GET /api/v2/availabilityZones
func (w *AvailabilityZonesDSWrapper) GetAvailabilityZones() (*gjson.Result, error) {
	client, err := w.NewClient(w.Config, "cce")
	if err != nil {
		return nil, err
	}

	uri := "/api/v2/availabilityZones"
	params := map[string]any{
		"locale": w.Get("locale"),
	}
	return httphelper.New(client).
		Method("GET").
		URI(uri).
		Query(params).
		Request().
		Result()
}

func (w *AvailabilityZonesDSWrapper) getAvailabilityZonesToSchema(body *gjson.Result) error {
	d := w.ResourceData
	mErr := multierror.Append(nil,
		d.Set("region", w.Config.GetRegion(w.ResourceData)),
		d.Set("availability_zones", schemas.SliceToList(*body,
			func(az gjson.Result) any {
				return map[string]any{
					"id":                  az.Get("id").Value(),
					"name":                az.Get("name").Value(),
					"display_name":        az.Get("displayName").Value(),
					"az_group_ids":        schemas.SliceToStrList(az.Get("azGroupIds")),
					"public_border_group": az.Get("publicBorderGroup").Value(),
					"category":            az.Get("category").Value(),
					"alias":               az.Get("alias").Value(),
				}
			},
		)),
	)
	return mErr.ErrorOrNil()
}
