package cce

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance"
)

func TestAccDataSourceCCEClusterNodeLabels_basic(t *testing.T) {
	dataSource := "data.huaweicloud_cce_cluster_node_labels.test"
	dc := acceptance.InitDataSourceCheck(dataSource)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
			acceptance.TestAccPreCheckCceClusterId(t)
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCCEClusterNodeLabels_basic(),
				Check: resource.ComposeTestCheckFunc(
					dc.CheckResourceExists(),
					resource.TestCheckResourceAttr(dataSource, "cluster_id", acceptance.HW_CCE_CLUSTER_ID),
					resource.TestCheckResourceAttrSet(dataSource, "node_pool_labels.#"),
				),
			},
		},
	})
}

func testAccDataSourceCCEClusterNodeLabels_basic() string {
	return fmt.Sprintf(`
data "huaweicloud_cce_cluster_node_labels" "test" {
  cluster_id = "%s"
}
`, acceptance.HW_CCE_CLUSTER_ID)
}
