// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccContractsDataSource(t *testing.T) {
	providerConfig := testAccProviderConfig(t)

	contractNumber := getenv(t, "OGO_CONTRACT_NUMBER")
	contractName := getenv(t, "OGO_CONTRACT_NAME")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `data "ogo_shield_contracts" "test" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ogo_shield_contracts.test", "contracts.0.number", contractNumber),
					resource.TestCheckResourceAttr("data.ogo_shield_contracts.test", "contracts.0.name", contractName),
					resource.TestCheckResourceAttrSet("data.ogo_shield_contracts.test", "contracts.0.cdn_enabled"),
					resource.TestCheckResourceAttrSet("data.ogo_shield_contracts.test", "contracts.0.secondary_cluster_enabled"),
				),
			},
		},
	})
}
