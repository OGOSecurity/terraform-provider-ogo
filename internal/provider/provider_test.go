// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	providerConfig = `
provider "ogo" {
  endpoint     = "%s"
  email        = "%s"
  organization = "%s"
  apikey       = "%s"
}
`
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"ogo": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccProviderConfig(t *testing.T) string {
	endpoint := getenvOrFatal(t, "OGO_ENDPOINT")
	email := getenvOrFatal(t, "OGO_EMAIL")
	organization := getenvOrFatal(t, "OGO_ORGANIZATION")
	apikey := getenvOrFatal(t, "OGO_APIKEY")

	return fmt.Sprintf(providerConfig, endpoint, email, organization, apikey)
}

type ClusterConfig struct {
	Uid           string
	Name          string
	Entrypoint4   string
	Entrypoint6   string
	EntrypointCdn string
}

func getClusterConfig(t *testing.T, prefix string) ClusterConfig {
	return ClusterConfig{
		Uid:           getenv(t, prefix+"_UID"),
		Name:          getenv(t, prefix+"_NAME"),
		Entrypoint4:   getenv(t, prefix+"_HOST4"),
		Entrypoint6:   getenv(t, prefix+"_HOST6"),
		EntrypointCdn: getenv(t, prefix+"_CDN_CNAME"),
	}
}

func getenv(t *testing.T, name string) string {
	value := os.Getenv(name)
	if value == "" {
		t.Logf("%s must be set", name)
	}
	return value
}

func getenvOrFatal(t *testing.T, name string) string {
	value := os.Getenv(name)
	if value == "" {
		t.Fatalf("%s must be set", name)
	}
	return value
}
