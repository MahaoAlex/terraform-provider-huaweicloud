---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_feature_gates"
description: |-
  Use this data source to get the feature gate status of CCE within HuaweiCloud.
---

# huaweicloud_cce_feature_gates

Use this data source to get the feature gate status of CCE within HuaweiCloud.

## Example Usage

```hcl
data "huaweicloud_cce_feature_gates" "test" {}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String) Specifies the region in which to query the resource.
  If omitted, the provider-level region will be used.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The data source ID.

* `feature_gates` - The status of the feature gates, in key/value pairs.
  The values are returned in string format.
