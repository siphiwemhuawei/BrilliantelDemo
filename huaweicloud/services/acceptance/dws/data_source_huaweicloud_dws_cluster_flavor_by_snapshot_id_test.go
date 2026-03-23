package dws

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance"
)

func TestAccDataClusterFlavorBySnapshotId_basic(t *testing.T) {
	dataSource := "data.huaweicloud_dws_cluster_flavor_by_snapshot_id.test"
	dc := acceptance.InitDataSourceCheck(dataSource)
	name := acceptance.RandomAccResourceName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
			acceptance.TestAccPreCheckDwsClusterId(t)
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataClusterFlavorBySnapshotId_basic(name),
				Check: resource.ComposeTestCheckFunc(
					dc.CheckResourceExists(),
					resource.TestMatchResourceAttr(dataSource, "flavors.#", regexp.MustCompile(`^[1-9]([0-9]*)?$`)),
					resource.TestCheckResourceAttrSet(dataSource, "flavors.0.id"),
					resource.TestCheckResourceAttrSet(dataSource, "flavors.0.code"),
					resource.TestCheckResourceAttrSet(dataSource, "flavors.0.version"),
					resource.TestCheckResourceAttrSet(dataSource, "flavors.0.status"),
				),
			},
		},
	})
}

func testAccDataClusterFlavorBySnapshotId_basic(name string) string {
	return fmt.Sprintf(`
resource "huaweicloud_dws_snapshot" "test" {
  cluster_id = "%[1]s"
  name       = "%[2]s"
}

data "huaweicloud_dws_cluster_flavor_by_snapshot_id" "test" {
  depends_on  = [huaweicloud_dws_snapshot.test]
  snapshot_id = huaweicloud_dws_snapshot.test.id
  type        = "snapshot"
}
`, acceptance.HW_DWS_CLUSTER_ID, name)
}
