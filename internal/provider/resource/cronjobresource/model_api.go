package cronjobresource

import (
	"context"
	"fmt"
	"strings"

	"github.com/alessio/shellescape"
	"github.com/google/shlex"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/containerclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/cronjobclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/containerv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/cronjobv2"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providerutil"
	"github.com/mittwald/terraform-provider-mittwald/internal/ptrutil"
	"github.com/mittwald/terraform-provider-mittwald/internal/valueutil"
)

func (m *ResourceModel) FromAPIModel(ctx context.Context, apiModel *cronjobv2.Cronjob, client mittwaldv2.Client) (res diag.Diagnostics) {
	m.ShortID = types.StringValue(apiModel.ShortId)
	m.ProjectID = valueutil.StringPtrOrNull(apiModel.ProjectId)
	m.Description = types.StringValue(apiModel.Description)
	m.Email = valueutil.StringPtrOrNull(apiModel.Email)
	m.Interval = types.StringValue(apiModel.Interval)
	m.Timezone = valueutil.StringPtrOrNull(apiModel.TimeZone)
	m.Active = types.BoolValue(apiModel.Active)
	m.ConcurrencyPolicy = valueutil.StringPtrOrNull(apiModel.ConcurrencyPolicy)
	m.Timeout = types.Int64Value(apiModel.Timeout)
	m.AppID = types.StringNull()
	m.Container = types.ObjectNull(resourceContainerAttrTypes)
	m.Destination = types.ObjectNull(resourceDestinationAttrTypes)

	if apiModel.Target != nil {
		if appTarget := apiModel.Target.AlternativeAppInstallationTarget; appTarget != nil {
			m.AppID = types.StringValue(appTarget.AppInstallationId)
			m.Destination = destinationFromAppTarget(ctx, &res, appTarget.Destination)
			return
		}

		if svcTarget := apiModel.Target.AlternativeServiceTargetResponse; svcTarget != nil {
			// The API only returns the service's short ID here, but the Terraform
			// state must always hold the full service ID. Resolve it by looking up
			// the service, which accepts either the full or the short ID.
			serviceID := resolveContainerServiceID(ctx, &res, client, svcTarget.StackId, svcTarget.ServiceShortId)
			m.Container = containerObjectFromAPI(ctx, &res, svcTarget.StackId, serviceID)
			m.Destination = destinationFromContainerCommand(ctx, &res, svcTarget.Command)
			return
		}
	}

	// Fallback for older API responses still using deprecated fields.
	m.AppID = types.StringValue(apiModel.AppId)
	if apiModel.Destination != nil {
		if u := apiModel.Destination.AlternativeCronjobUrl; u != nil {
			m.Destination = ResourceDestinationURLModel(u.Url).AsDestinationModel().AsObject(ctx, &res)
		}

		if c := apiModel.Destination.AlternativeCronjobCommand; c != nil {
			cmdModel := ResourceDestinationCommandModel{}

			res.Append(cmdModel.FromAPIModel(ctx, c)...)
			m.Destination = cmdModel.AsDestinationModel(ctx, &res).AsObject(ctx, &res)
		}
	}
	return
}

func (m *ResourceModel) ToCreateRequest(ctx context.Context, d *diag.Diagnostics) cronjobclientv2.CreateCronjobRequest {
	active := true
	if !m.Active.IsNull() && !m.Active.IsUnknown() {
		active = m.Active.ValueBool()
	}

	timeout := int64(0)
	if !m.Timeout.IsNull() && !m.Timeout.IsUnknown() {
		timeout = m.Timeout.ValueInt64()
	}

	createCronjobBody := cronjobv2.CronjobRequest{
		Description: m.Description.ValueString(),
		Active:      active,
		Interval:    m.Interval.ValueString(),
		Timeout:     timeout,
		Target:      m.toRequestTarget(ctx, d),
	}

	if !m.Email.IsNull() {
		createCronjobBody.Email = m.Email.ValueStringPointer()
	}

	if !m.Timezone.IsNull() {
		createCronjobBody.TimeZone = m.Timezone.ValueStringPointer()
	}

	if !m.ConcurrencyPolicy.IsNull() && !m.ConcurrencyPolicy.IsUnknown() {
		createCronjobBody.ConcurrencyPolicy = ptrutil.To(cronjobv2.ConcurrencyPolicy(m.ConcurrencyPolicy.ValueString()))
	}

	return cronjobclientv2.CreateCronjobRequest{
		ProjectID: m.ProjectID.ValueString(),
		Body:      createCronjobBody,
	}
}

func (m *ResourceModel) ToUpdateRequest(ctx context.Context, d *diag.Diagnostics, current *ResourceModel) cronjobclientv2.UpdateCronjobRequest { //nolint:gocognit // pre-existing; split up when touched
	body := cronjobclientv2.UpdateCronjobRequestBody{}

	if !m.Description.Equal(current.Description) && !m.Description.IsNull() {
		body.Description = ptrutil.To(m.Description.ValueString())
	}

	if !m.Interval.Equal(current.Interval) {
		body.Interval = ptrutil.To(m.Interval.ValueString())
	}

	if !m.Email.Equal(current.Email) && !m.Email.IsNull() {
		body.Email = m.Email.ValueStringPointer()
	}

	if !m.Timezone.Equal(current.Timezone) && !m.Timezone.IsNull() {
		body.TimeZone = m.Timezone.ValueStringPointer()
	}

	if !m.Active.Equal(current.Active) && !m.Active.IsUnknown() {
		body.Active = m.Active.ValueBoolPointer()
	}

	if !m.ConcurrencyPolicy.Equal(current.ConcurrencyPolicy) && !m.ConcurrencyPolicy.IsUnknown() {
		body.ConcurrencyPolicy = ptrutil.To(cronjobv2.ConcurrencyPolicy(m.ConcurrencyPolicy.ValueString()))
	}

	if !m.Timeout.Equal(current.Timeout) && !m.Timeout.IsUnknown() {
		body.Timeout = m.Timeout.ValueInt64Pointer()
	}

	// The API requires a destination on every update. Always send the target,
	// even when it did not change; otherwise updates that only touch other
	// fields (for example the interval) fail with "destination is required".
	// See https://github.com/mittwald/terraform-provider-mittwald/issues/49.
	body.Target = m.toUpdateRequestTarget(ctx, d)

	return cronjobclientv2.UpdateCronjobRequest{
		Body:      body,
		CronjobID: m.ID.ValueString(),
	}
}

func (m *ResourceModel) ToDeleteRequest() cronjobclientv2.DeleteCronjobRequest {
	return cronjobclientv2.DeleteCronjobRequest{
		CronjobID: m.ID.ValueString(),
	}
}

func (m *ResourceDestinationCommandModel) FromAPIModel(ctx context.Context, apiModel *cronjobv2.CronjobCommand) (res diag.Diagnostics) {
	m.Interpreter = types.StringValue(apiModel.Interpreter)
	m.Path = types.StringValue(apiModel.Path)

	if apiModel.Parameters != nil {
		// The API stores all parameters as a single shell-style string. Split it
		// back into individual arguments using shell quoting rules, which is the
		// inverse of the shellescape.Quote applied when writing them.
		paramValues, err := shlex.Split(*apiModel.Parameters)
		if err != nil {
			res.AddError("Could not parse cron job command parameters", err.Error())
			return
		}

		params, d := types.ListValueFrom(ctx, types.StringType, paramValues)

		res.Append(d...)
		m.Parameters = params
	} else {
		m.Parameters = types.ListNull(types.StringType)
	}

	return
}

func (m *ResourceModel) toRequestTarget(ctx context.Context, d *diag.Diagnostics) *cronjobv2.CronjobRequestTarget {
	dest := m.GetDestination(ctx, d)
	if container, ok := m.GetContainer(ctx, d); ok {
		serviceTarget := cronjobv2.ServiceTarget{
			StackId:           container.StackID.ValueString(),
			ServiceIdentifier: container.ServiceID.ValueString(),
			Command:           renderContainerCommand(ctx, d, dest.ContainerCommand),
		}

		return &cronjobv2.CronjobRequestTarget{AlternativeServiceTarget: &serviceTarget}
	}

	appTarget := cronjobv2.AppInstallationTarget{
		AppInstallationId: m.AppID.ValueString(),
	}
	if url, ok := dest.GetURL(ctx, d); ok {
		urlModel := url.AsAPIModel()
		appTarget.Destination.AlternativeCronjobUrl = &urlModel
	}
	if cmd, ok := dest.GetCommand(ctx, d); ok {
		cmdModel := cmd.AsAPIModel()
		appTarget.Destination.AlternativeCronjobCommand = &cmdModel
	}

	return &cronjobv2.CronjobRequestTarget{AlternativeAppInstallationTarget: &appTarget}
}

func (m *ResourceModel) toUpdateRequestTarget(ctx context.Context, d *diag.Diagnostics) *cronjobclientv2.UpdateCronjobRequestBodyTarget {
	dest := m.GetDestination(ctx, d)
	if container, ok := m.GetContainer(ctx, d); ok {
		serviceTarget := cronjobv2.ServiceTarget{
			StackId:           container.StackID.ValueString(),
			ServiceIdentifier: container.ServiceID.ValueString(),
			Command:           renderContainerCommand(ctx, d, dest.ContainerCommand),
		}

		return &cronjobclientv2.UpdateCronjobRequestBodyTarget{AlternativeServiceTarget: &serviceTarget}
	}

	appTarget := cronjobv2.AppInstallationTarget{
		AppInstallationId: m.AppID.ValueString(),
	}
	if url, ok := dest.GetURL(ctx, d); ok {
		urlModel := url.AsAPIModel()
		appTarget.Destination.AlternativeCronjobUrl = &urlModel
	}
	if cmd, ok := dest.GetCommand(ctx, d); ok {
		cmdModel := cmd.AsAPIModel()
		appTarget.Destination.AlternativeCronjobCommand = &cmdModel
	}

	return &cronjobclientv2.UpdateCronjobRequestBodyTarget{AlternativeAppInstallationTarget: &appTarget}
}

func renderContainerCommand(ctx context.Context, d *diag.Diagnostics, commandList types.List) string {
	var commandParts []string
	d.Append(commandList.ElementsAs(ctx, &commandParts, false)...)
	if len(commandParts) == 0 {
		return ""
	}

	quoted := make([]string, 0, len(commandParts))
	for _, p := range commandParts {
		quoted = append(quoted, shellescape.Quote(p))
	}

	return strings.Join(quoted, " ")
}

func destinationFromContainerCommand(ctx context.Context, d *diag.Diagnostics, command string) types.Object {
	// The API stores the container command as a single shell-style string. Split
	// it back into individual arguments using shell quoting rules, which is the
	// inverse of the shellescape.Quote applied when writing them.
	commandParts, err := shlex.Split(command)
	if err != nil {
		d.AddWarning(
			"Could not parse container command from API response",
			fmt.Sprintf("The command %q could not be split into individual arguments (%s). The full command is kept as a single list element.", command, err),
		)
		// Keep provider state stable even for unexpected command strings returned by the API.
		commandParts = []string{command}
	}

	out := ResourceDestinationModel{
		URL:     types.StringNull(),
		Command: types.ObjectNull(resourceDestinationCommandAttrTypes),
	}

	containerCommand, listDiags := types.ListValueFrom(ctx, types.StringType, commandParts)
	d.Append(listDiags...)
	out.ContainerCommand = containerCommand

	return out.AsObject(ctx, d)
}

func destinationFromAppTarget(ctx context.Context, d *diag.Diagnostics, destination cronjobv2.AppInstallationTargetDestination) types.Object {
	if u := destination.AlternativeCronjobUrl; u != nil {
		return ResourceDestinationURLModel(u.Url).AsDestinationModel().AsObject(ctx, d)
	}

	if c := destination.AlternativeCronjobCommand; c != nil {
		cmdModel := ResourceDestinationCommandModel{}
		d.Append(cmdModel.FromAPIModel(ctx, c)...)
		return cmdModel.AsDestinationModel(ctx, d).AsObject(ctx, d)
	}

	return types.ObjectNull(resourceDestinationAttrTypes)
}

// resolveContainerServiceID resolves the full service ID for a given service
// short ID within a stack. The cron job API returns only the service's short ID
// when a cron job targets a container, but the Terraform state must always hold
// the full service ID (the user may have configured it as a full UUID). The
// GetService endpoint accepts either the full or the short ID and returns the
// full ID.
func resolveContainerServiceID(ctx context.Context, d *diag.Diagnostics, client mittwaldv2.Client, stackID, serviceShortID string) string {
	service := providerutil.
		Try[*containerv2.ServiceResponse](d, "API error while fetching container service").
		DoValResp(client.Container().GetService(ctx, containerclientv2.GetServiceRequest{
			StackID:   stackID,
			ServiceID: serviceShortID,
		}))

	if d.HasError() {
		return serviceShortID
	}

	return service.Id
}

func containerObjectFromAPI(ctx context.Context, d *diag.Diagnostics, stackID, serviceID string) types.Object {
	obj, d2 := types.ObjectValueFrom(ctx, resourceContainerAttrTypes, ResourceContainerModel{
		StackID:   types.StringValue(stackID),
		ServiceID: types.StringValue(serviceID),
	})
	d.Append(d2...)
	return obj
}
