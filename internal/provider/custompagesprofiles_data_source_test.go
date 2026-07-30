// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCustomPagesProfilesDataSource(t *testing.T) {
	providerConfig := testAccProviderConfig(t)

	customPagesProfilesUid := getenv(t, "OGO_CUSTOMPAGESPROFILES_UID")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `data "ogo_shield_custompagesprofiles" "test" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ogo_shield_custompagesprofiles.test", "custompagesprofiles.#", "1"),
					resource.TestCheckResourceAttr("data.ogo_shield_custompagesprofiles.test", "custompagesprofiles.0.uid", customPagesProfilesUid),
					resource.TestCheckResourceAttr("data.ogo_shield_custompagesprofiles.test", "custompagesprofiles.0.name", "UnitTest"),
					resource.TestCheckResourceAttr("data.ogo_shield_custompagesprofiles.test", "custompagesprofiles.0.comment", "Bla bla bla"),
				),
			},
		},
	})
}
