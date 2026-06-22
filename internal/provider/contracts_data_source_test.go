// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccContractsDataSource(t *testing.T) {
	providerConfig := testAccProviderConfig()

	contractNumber := os.Getenv("OGO_CONTRACT_NUMBER")
	if contractNumber == "" {
		t.Errorf("OGO_CONTRACT_NUMBER must be set")
	}

	contractName := os.Getenv("OGO_CONTRACT_NAME")
	if contractName == "" {
		t.Errorf("OGO_CONTRACT_NAME must be set")
	}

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
