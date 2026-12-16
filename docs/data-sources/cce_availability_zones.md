---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_availability_zones"
description: |-
  Use this data source to get the list of CCE availability zones within HuaweiCloud.
---

# huaweicloud_cce_availability_zones

Use this data source to get the list of CCE availability zones within HuaweiCloud.

## Example Usage

```hcl
data "huaweicloud_cce_availability_zones" "test" {
  locale = "en-us"
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String) Specifies the region in which to query the resource.
  If omitted, the provider-level region will be used.

* `locale` - (Optional, String) Specifies the locale used to display the availability zone names.
  Valid values are **zh-cn** and **en-us**.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The data source ID.

* `availability_zones` - The list of CCE availability zones.
  The [availability_zones](#availability_zones_struct) structure is documented below.

<a name="availability_zones_struct"></a>
The `availability_zones` block supports:

* `id` - The ID of the availability zone.

* `name` - The name of the availability zone.

* `display_name` - The display name of the availability zone.

* `az_group_ids` - The IDs of the availability zone groups to which the availability zone belongs.

* `public_border_group` - The public border group of the availability zone.

* `category` - The category of the availability zone.

* `alias` - The alias of the availability zone.
