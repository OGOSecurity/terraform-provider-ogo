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
	secondaryCluster := getClusterConfig(t, "OGO_SECONDARY_CLUSTER")

	var secondaryPrefix string
	var primaryPrefix string
	if cluster.Name > secondaryCluster.Name {
		secondaryPrefix = "clusters.0."
		primaryPrefix = "clusters.1."
	} else {
		secondaryPrefix = "clusters.1."
		primaryPrefix = "clusters.0."
	}

	t.Logf("primary:%s, secondary: %s", primaryPrefix, secondaryPrefix)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `data "ogo_shield_clusters" "test" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", "clusters.#", "2"),

					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"entrypoint4", secondaryCluster.Entrypoint4),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"entrypoint6", secondaryCluster.Entrypoint6),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"ips_to_whitelist.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"name", secondaryCluster.Name),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"supported_cdns.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"supports_cache", "false"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"supports_ipv6_origins", "false"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"supports_mtls", "true"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", secondaryPrefix+"uid", secondaryCluster.Uid),

					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"entrypoint4", cluster.Entrypoint4),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"entrypoint6", cluster.Entrypoint6),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"ips_to_whitelist.#", "2"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"name", cluster.Name),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"supported_cdns.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"supports_cache", "true"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"supports_ipv6_origins", "true"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"supports_mtls", "true"),
					resource.TestCheckResourceAttr("data.ogo_shield_clusters.test", primaryPrefix+"uid", cluster.Uid),
				),
			},
		},
	})
}
