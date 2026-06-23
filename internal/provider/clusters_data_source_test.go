// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccClustersDataSource(t *testing.T) {
	providerConfig := testAccProviderConfig(t)

	cluster := getClusterConfig(t, "OGO_CLUSTER")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `data "ogo_shield_clusters" "test" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.entrypoint4", cluster.Entrypoint4),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.entrypoint6", cluster.Entrypoint6),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.ips_to_whitelist.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.name", cluster.Name),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.supported_cdns.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.supports_cache", "false"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.supports_ipv6_origins", "false"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.supports_mtls", "true"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.0.uid", cluster.Uid),
				),
			},
		},
	})
}
