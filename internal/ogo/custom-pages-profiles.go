// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package ogosecurity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (c *Client) GetAllCustomPagesProfiles() ([]CustomPagesProfile, error) {
	req, err := http.NewRequest("GET", c.url(), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := CustomPagesProfilesResponse{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return resp.CustomPagesProfiles, nil
}

func (c *Client) GetCustomPagesProfile(customPagesProfileUid string) (*CustomPagesProfile, error) {
	req, err := http.NewRequest("GET", c.url(customPagesProfileUid), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := CustomPagesProfile{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *Client) CreateCustomPagesProfile(customPagesProfile CustomPagesProfile) (*CustomPagesProfile, error) {
	rb, err := json.Marshal(customPagesProfile)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.url(), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := CustomPagesProfile{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *Client) UpdateCustomPagesProfile(customPagesProfile CustomPagesProfile) (*CustomPagesProfile, error) {
	uid := customPagesProfile.Uid
	customPagesProfile.Uid = ""
	if uid == "" {
		return nil, fmt.Errorf("UID is required for update")
	}

	rb, err := json.Marshal(customPagesProfile)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PUT", c.url(uid), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	resp := CustomPagesProfile{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *Client) DeleteCustomPagesProfile(customPagesProfileUid string) error {
	req, err := http.NewRequest("DELETE", c.url(customPagesProfileUid), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req)
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) url(args ...string) string {
	url := c.HostBaseURL + "/custom-pages-profiles"
	if len(args) > 0 {
		url = url + "/" + strings.Join(args, "/")
	}
	return url
}
