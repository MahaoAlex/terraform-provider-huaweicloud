---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_cluster_node_labels"
description: |-
  Use this data source to get the node labels of a CCE cluster within HuaweiCloud.
---

# huaweicloud_cce_cluster_node_labels

Use this data source to get all node labels in a CCE cluster, grouped by node pool, within HuaweiCloud.

## Example Usage

```hcl
variable "cluster_id" {}

data "huaweicloud_cce_cluster_node_labels" "test" {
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

* `node_pool_labels` - The list of node labels in the cluster, grouped by node pool.
  The [node_pool_labels](#node_pool_labels_struct) structure is documented below.

<a name="node_pool_labels_struct"></a>
The `node_pool_labels` block supports:

* `node_pool_id` - The ID of the node pool. The default node pool is **DefaultPool**.

* `labels` - The labels of the node pool.
  The [labels](#node_pool_labels_labels_struct) structure is documented below.

<a name="node_pool_labels_labels_struct"></a>
The `labels` block supports:

* `key` - The key of the label.

* `values` - The values of the label, sorted in ascending order.
