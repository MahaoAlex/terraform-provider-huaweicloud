---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_cluster_endpoints"
description: |-
  Use this data source to get the access addresses of a CCE cluster within HuaweiCloud.
---

# huaweicloud_cce_cluster_endpoints

Use this data source to get the access addresses of a CCE cluster within HuaweiCloud.

-> The `huaweicloud_cce_cluster` data source also provides an `endpoints` attribute, which contains the
   access URLs and their types (`Internal` or `External`) returned by the cluster details API. This data source
   calls the cluster access address API and additionally returns the private endpoint, public endpoint,
   dynamic EIP flag and EIP bandwidth information of the cluster.
   The `private_endpoint` corresponds to the `Internal` address, and the `public_endpoint` corresponds to the
   `External` address (it can be an empty string when no EIP is bound).

## Example Usage

```hcl
variable "cluster_id" {}

data "huaweicloud_cce_cluster_endpoints" "test" {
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

* `private_endpoint` - The private access address of the cluster. For an HA cluster, it is the VIP.

* `public_endpoint` - The public access address of the cluster.

* `is_dynamic` - Whether the EIP is dynamically created.

* `eip` - The EIP information of the cluster.
  The [eip](#cluster_endpoints_eip_struct) structure is documented below.

<a name="cluster_endpoints_eip_struct"></a>
The `eip` block supports:

* `bandwidth` - The bandwidth information of the EIP.
  The [bandwidth](#cluster_endpoints_bandwidth_struct) structure is documented below.

<a name="cluster_endpoints_bandwidth_struct"></a>
The `bandwidth` block supports:

* `size` - The bandwidth size of the EIP.

* `sharetype` - The bandwidth type of the EIP.
  + **PER**: Dedicated bandwidth.
  + **WHOLE**: Shared bandwidth.
