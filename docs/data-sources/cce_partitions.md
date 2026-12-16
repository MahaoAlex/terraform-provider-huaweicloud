---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_partitions"
description: |-
  Use this data source to get the list of CCE partitions within HuaweiCloud.
---

# huaweicloud_cce_partitions

Use this data source to get the list of partitions in a CCE cluster within HuaweiCloud.

## Example Usage

```hcl
variable "cluster_id" {}

data "huaweicloud_cce_partitions" "test" {
  cluster_id = var.cluster_id
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String) Specifies the region in which to query the resource.
  If omitted, the provider-level region will be used.

* `cluster_id` - (Required, String) Specifies the ID of the CCE cluster.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The data source ID.

* `partitions` - The list of partitions in the CCE cluster.
  The [partitions](#partitions_struct) structure is documented below.

<a name="partitions_struct"></a>
The `partitions` block supports:

* `name` - The name of the partition.

* `creation_timestamp` - The creation timestamp of the partition.

* `category` - The category of the partition.

* `public_border_group` - The public border group of the partition.

* `partition_subnet_id` - The subnet ID of the partition host network.

* `container_subnet_ids` - The subnet IDs of the partition container network.
