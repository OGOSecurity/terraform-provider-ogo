// Copyright (c) OGO Security, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

type syncFunc[T any] = func(site T) (*T, error)
type toOgoTypeFunc[T any, R interface{}] = func(resource *R, diagnostics *diag.Diagnostics) *T
type updatePlanFunc[T any, R interface{}] = func(plan *R, site *T, respDiagnostics *diag.Diagnostics)

func syncResource[T any, R interface{}](
	ctx context.Context,
	reqPlan *tfsdk.Plan,
	respDiagnostics *diag.Diagnostics,
	respState *tfsdk.State,
	resType string,
	opName string,
	syncFn syncFunc[T],
	toOgoTypeFn toOgoTypeFunc[T, R],
	updatePlanFn updatePlanFunc[T, R],
) {
	// Retrieve values from plan
	var plan R
	diags := reqPlan.Get(ctx, &plan)
	respDiagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	ogoResource := toOgoTypeFn(&plan, respDiagnostics)
	if ogoResource == nil {
		return
	}

	ogoResource, err := syncFn(*ogoResource)
	if err != nil {
		respDiagnostics.AddError(
			"Error "+opName+" "+resType,
			"Could not "+opName+" "+resType+", unexpected error: "+err.Error(),
		)
		return
	}

	updatePlanFn(&plan, ogoResource, respDiagnostics)

	// Set state to fully populated data
	diags = respState.Set(ctx, plan)
	respDiagnostics.Append(diags...)
	if respDiagnostics.HasError() {
		return
	}
}
