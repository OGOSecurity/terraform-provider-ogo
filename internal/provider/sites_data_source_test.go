// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSitesDataSource(t *testing.T) {
	providerConfig := testAccProviderConfig(t)

	cluster := getClusterConfig(t, "OGO_CLUSTER")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
			resource "ogo_shield_site" "foo" {
			  domain_name             = "foo.example.com"
			  cluster_uid             = "` + cluster.Uid + `"
			  origin_server           = "172.18.1.12"
			}
			resource "ogo_shield_site" "bar" {
			  domain_name             = "bar.example.com"
			  cluster_uid             = "` + cluster.Uid + `"
			  origin_server           = "172.18.1.12"
			}
			`,
			},
			{
				Config: providerConfig + `
			data "ogo_shield_sites" "test" {}
			`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ogo_shield_sites.test", "sites.#", "2"),

					resource.TestCheckResourceAttr("data.ogo_shield_sites.test", "sites.0.domain_name", "bar.example.com"),
					resource.TestCheckResourceAttr("data.ogo_shield_sites.test", "sites.1.domain_name", "foo.example.com"),
				),
			},
		},
	})
}
