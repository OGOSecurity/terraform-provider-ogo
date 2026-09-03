// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package ogosecurity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

func (c *Client) GetAllSites() ([]SiteDomainName, error) {
	var sites []SiteDomainName
	var page *SitesDomainNameResponse
	for page == nil || !page.Last {
		req, err := http.NewRequest("GET", fmt.Sprintf("%s/sites?size=1000", c.HostBaseURL), nil)
		if err != nil {
			return nil, err
		}

		body, err := c.doRequest(req)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(body, &page)
		if err != nil {
			return nil, err
		}
		sites = slices.Concat(sites, page.Content)
	}

	return sites, nil
}

// Returns a specific site.
func (c *Client) GetSite(siteDomainName string) (*Site, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/sites/%s", c.HostBaseURL, siteDomainName), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := Site{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Create new site.
func (c *Client) CreateSite(site Site) (*Site, error) {
	rb, err := json.Marshal(site)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/sites", c.HostBaseURL), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := Site{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Update existing site.
func (c *Client) UpdateSite(site Site) (*Site, error) {
	rb, err := json.Marshal(site)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/sites/%s", c.HostBaseURL, site.DomainName), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := Site{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Delete existing site.
func (c *Client) DeleteSite(siteDomainName string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/sites/%s", c.HostBaseURL, siteDomainName), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req)
	if err != nil {
		return err
	}

	return nil
}
