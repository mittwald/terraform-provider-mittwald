package appresource

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/projectclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/appv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/projectv2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiext"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providerutil"
	"github.com/mittwald/terraform-provider-mittwald/internal/valueutil"
)

func (m *ResourceModel) ToCreateRequestWithUpdaters(ctx context.Context, d *diag.Diagnostics, appClient apiext.AppClient) (appclientv2.RequestAppinstallationRequest, []apiext.AppInstallationUpdater) {
	return m.ToCreateRequest(ctx, d, appClient), m.ToCreateUpdaters()
}

func (m *ResourceModel) ToCreateUpdaters() []apiext.AppInstallationUpdater {
	updaters := make([]apiext.AppInstallationUpdater, 0)

	if !m.DocumentRoot.IsNull() {
		updaters = append(updaters, apiext.UpdateAppInstallationDocumentRoot(m.DocumentRoot.ValueString()))
	}

	// The app installation request does not accept autoUpdatesActivated, so
	// it needs to be patched in after the installation was created.
	if !m.AutoUpdatesActivated.IsNull() && !m.AutoUpdatesActivated.IsUnknown() {
		updaters = append(updaters, apiext.UpdateAppInstallationAutoUpdatesActivated(m.AutoUpdatesActivated.ValueBool()))
	}

	return updaters
}

func (m *ResourceModel) ToCreateRequest(ctx context.Context, d *diag.Diagnostics, appClient apiext.AppClient) (r appclientv2.RequestAppinstallationRequest) {
	tflog.Debug(ctx, "building create request for app", map[string]any{"app": m.App.ValueString()})

	appID, ok := apiext.AppNames[m.App.ValueString()]
	if !ok {
		d.AddAttributeError(path.Root("app"), "invalid value", fmt.Sprintf("app %s not found", m.App.ValueString()))
		return
	}

	r.ProjectID = m.ProjectID.ValueString()

	b := &r.Body
	b.Description = m.Description.ValueString()

	if !m.InstallationPath.IsNull() && !m.InstallationPath.IsUnknown() {
		b.InstallationPath = m.InstallationPath.ValueStringPointer()
	}

	appVersions := providerutil.
		Try[*[]appv2.AppVersion](d, "error while listing app versions").
		DoValResp(appClient.ListAppversions(ctx, appclientv2.ListAppversionsRequest{AppID: appID}))

	for _, appVersion := range *appVersions {
		if appVersion.InternalVersion == m.Version.ValueString() {
			b.AppVersionId = appVersion.Id
		}
	}

	b.UserInputs = m.userInputsToSavedUserInputs(d)

	b.SystemSoftware = providerutil.
		Try[map[string]appv2.DesiredSystemSoftware](d, "error while building system software").
		DoVal(m.dependenciesToDesiredSystemSoftware(ctx, appClient))

	return
}

func (m *ResourceModel) ToUpdateUpdaters(ctx context.Context, d *diag.Diagnostics, current *ResourceModel, appClient apiext.AppClient) []apiext.AppInstallationUpdater {
	updaters := make([]apiext.AppInstallationUpdater, 0)

	// add skips nil updaters, which the resolving helpers below return on
	// error (the error itself is recorded in d, and the caller checks it
	// before sending the patch).
	add := func(u apiext.AppInstallationUpdater) {
		if u != nil {
			updaters = append(updaters, u)
		}
	}

	if !m.Description.Equal(current.Description) {
		add(apiext.UpdateAppInstallationDescription(m.Description.ValueString()))
	}

	if !m.DocumentRoot.Equal(current.DocumentRoot) {
		add(apiext.UpdateAppInstallationDocumentRoot(m.DocumentRoot.ValueString()))
	}

	if !m.AutoUpdatesActivated.IsNull() && !m.AutoUpdatesActivated.IsUnknown() && !m.AutoUpdatesActivated.Equal(current.AutoUpdatesActivated) {
		add(apiext.UpdateAppInstallationAutoUpdatesActivated(m.AutoUpdatesActivated.ValueBool()))
	}

	if !m.Version.Equal(current.Version) {
		add(providerutil.
			Try[apiext.AppInstallationUpdater](d, "error while resolving the app version").
			DoVal(m.appVersionUpdater(ctx, appClient)))
	}

	if !m.UserInputs.Equal(current.UserInputs) {
		add(apiext.UpdateAppInstallationUserInputs(m.userInputsToSavedUserInputs(d)))
	}

	if !m.Dependencies.Equal(current.Dependencies) {
		add(providerutil.
			Try[apiext.AppInstallationUpdater](d, "error while building dependency updaters").
			DoVal(m.dependenciesToUpdater(ctx, appClient, &current.Dependencies)))
	}

	return updaters
}

// userInputsToSavedUserInputs converts the configured user inputs into the
// list format that both the app installation request and the patch request
// expect. Elements of an unexpected type are reported as attribute errors and
// skipped.
func (m *ResourceModel) userInputsToSavedUserInputs(d *diag.Diagnostics) []appv2.SavedUserInput {
	var userInputs []appv2.SavedUserInput

	for key, value := range m.UserInputs.Elements() {
		s, ok := value.(types.String)
		if !ok {
			d.AddAttributeError(path.Root("user_inputs").AtMapKey(key), "invalid type", fmt.Sprintf("expected string, got %T", value))
			continue
		}

		userInputs = append(userInputs, appv2.SavedUserInput{
			Name:  key,
			Value: s.ValueString(),
		})
	}

	return userInputs
}

// appVersionUpdater resolves the configured app version (an exact internal
// version string, as on creation) to the app version ID the patch request
// expects, and returns the updater applying the version change.
func (m *ResourceModel) appVersionUpdater(ctx context.Context, appClient apiext.AppClient) (apiext.AppInstallationUpdater, error) {
	appID, ok := apiext.AppNames[m.App.ValueString()]
	if !ok {
		return nil, fmt.Errorf("app %s not found", m.App.ValueString())
	}

	appVersions, _, err := appClient.ListAppversions(ctx, appclientv2.ListAppversionsRequest{AppID: appID})
	if err != nil {
		return nil, err
	}

	for _, appVersion := range *appVersions {
		if appVersion.InternalVersion == m.Version.ValueString() {
			return apiext.UpdateAppInstallationAppVersion(appVersion.Id), nil
		}
	}

	return nil, fmt.Errorf("version %s not found for app %s", m.Version.ValueString(), m.App.ValueString())
}

func (m *ResourceModel) ToDeleteRequest() appclientv2.UninstallAppinstallationRequest {
	return appclientv2.UninstallAppinstallationRequest{
		AppInstallationID: m.ID.ValueString(),
	}
}

func (m *ResourceModel) FromAPIModel(ctx context.Context, appInstallation *appv2.AppInstallation, client mittwaldv2.Client) (res diag.Diagnostics) { //nolint:gocognit // pre-existing; split up when touched
	appClient := apiext.NewAppClient(client)
	projectClient := client.Project()

	appDesiredVersion := providerutil.
		Try[*appv2.AppVersion](&res, "error while fetching app version").
		DoValResp(appClient.GetAppversion(ctx, appclientv2.GetAppversionRequest{AppID: appInstallation.AppId, AppVersionID: appInstallation.AppVersion.Desired}))

	project := providerutil.
		Try[*projectv2.Project](&res, "error while fetching project").
		DoValResp(projectClient.GetProject(ctx, projectclientv2.GetProjectRequest{ProjectID: appInstallation.ProjectId}))

	if res.HasError() {
		return
	}

	m.ShortID = types.StringValue(appInstallation.ShortId)
	m.ProjectID = types.StringValue(appInstallation.ProjectId)
	m.InstallationPath = types.StringValue(appInstallation.InstallationPath)
	m.InstallationPathAbsolute = types.StringValue(project.Directories["Web"] + appInstallation.InstallationPath)

	if project.ClusterID != nil && project.ClusterDomain != nil {
		m.SSHHost = types.StringValue(fmt.Sprintf("ssh.%s.%s", *project.ClusterID, *project.ClusterDomain))
	} else {
		m.SSHHost = types.StringNull()
	}

	m.App = func() types.String {
		for key, appID := range apiext.AppNames {
			if appID == appInstallation.AppId {
				return types.StringValue(key)
			}
		}
		return types.StringNull()
	}()

	m.DocumentRoot = valueutil.StringPtrOrNull(appInstallation.CustomDocumentRoot)
	m.Description = valueutil.StringOrNull(appInstallation.Description)
	m.Version = types.StringValue(appDesiredVersion.InternalVersion)
	// update_policy is deprecated and no longer sent to the API, so the
	// configured value is kept as-is instead of being read back.
	m.AutoUpdatesActivated = valueutil.BoolPtrOrNull(appInstallation.AutoUpdatesActivated)

	if appInstallation.LinkedDatabases != nil {
		databases := make([]DatabaseModel, 0)
		for _, db := range appInstallation.LinkedDatabases {
			model := DatabaseModel{
				ID:      types.StringValue(db.DatabaseId),
				Kind:    types.StringValue(string(db.Kind)),
				Purpose: types.StringValue(string(db.Purpose)),
			}

			if db.DatabaseUserIds != nil {
				userID, ok := db.DatabaseUserIds["admin"]
				if ok {
					model.UserID = types.StringValue(userID)
				}
			}

			databases = append(databases, model)
		}

		databaseModels, d := types.SetValueFrom(ctx, &databaseModelAttrType, databases)
		res.Append(d...)

		m.Databases = databaseModels
	} else {
		m.Databases, _ = types.SetValue(&databaseModelAttrType, nil)
	}

	if appInstallation.AppVersion.Current != nil {
		appCurrentVersion := providerutil.
			Try[*appv2.AppVersion](&res, "error while fetching app version").
			DoValResp(appClient.GetAppversion(ctx, appclientv2.GetAppversionRequest{AppID: appInstallation.AppId, AppVersionID: *appInstallation.AppVersion.Current}))
		if appCurrentVersion != nil {
			m.VersionCurrent = types.StringValue(appCurrentVersion.InternalVersion)
		}
	}

	if appInstallation.SystemSoftware != nil {
		m.Dependencies = InstalledSystemSoftwareToDependencyModelMap(ctx, res, appClient, appInstallation.SystemSoftware, m.Dependencies)
	}

	return
}

// dependenciesToDesiredSystemSoftware resolves the configured dependencies into
// the map of desired system software that both the app installation request and
// the patch request expect (keyed by system software ID).
func (m *ResourceModel) dependenciesToDesiredSystemSoftware(ctx context.Context, appClient apiext.AppClient) (map[string]appv2.DesiredSystemSoftware, error) {
	if m.Dependencies.IsNull() || m.Dependencies.IsUnknown() {
		return nil, nil
	}

	desired := make(map[string]appv2.DesiredSystemSoftware)

	for name, options := range m.Dependencies.Elements() {
		dependency, ok, err := appClient.GetSystemsoftwareByName(ctx, name)
		if err != nil {
			return nil, err
		} else if !ok {
			return nil, fmt.Errorf("dependency %s not found", name)
		}

		optionsObj, ok := options.(types.Object)
		if !ok {
			return nil, fmt.Errorf("expected types.Object, got %T", options)
		}

		optionsModel := DependencyModel{}
		optionsObj.As(ctx, &optionsModel, basetypes.ObjectAsOptions{})

		versions, err := appClient.SelectSystemsoftwareVersion(ctx, dependency.Id, optionsModel.Version.ValueString())
		if err != nil {
			return nil, err
		}

		recommended, ok := versions.Recommended()
		if !ok {
			return nil, fmt.Errorf("no recommended version found for %s", name)
		}

		desired[dependency.Id] = appv2.DesiredSystemSoftware{
			SystemSoftwareVersion: &recommended.Id,
		}
	}

	if len(desired) == 0 {
		return nil, nil
	}

	return desired, nil
}

func (m *ResourceModel) dependenciesToUpdater(ctx context.Context, appClient apiext.AppClient, currentDependencies *types.Map) (apiext.AppInstallationUpdater, error) { //nolint:gocognit // pre-existing; split up when touched
	updater := make(apiext.AppInstallationUpdaterChain, 0)

	desired, err := m.dependenciesToDesiredSystemSoftware(ctx, appClient)
	if err != nil {
		return nil, err
	}

	for systemSoftwareID, software := range desired {
		updater = append(
			updater,
			apiext.UpdateAppInstallationSystemSoftware(
				systemSoftwareID,
				*software.SystemSoftwareVersion,
			),
		)
	}

	if currentDependencies != nil {
		seen := make(map[string]struct{})
		for name := range m.Dependencies.Elements() {
			seen[name] = struct{}{}
		}

		for name := range currentDependencies.Elements() {
			if _, ok := seen[name]; !ok {
				dependency, ok, err := appClient.GetSystemsoftwareByName(ctx, name)
				if err != nil {
					return nil, err
				} else if !ok {
					return nil, fmt.Errorf("dependency %s not found", name)
				}

				updater = append(updater, apiext.RemoveAppInstallationSystemSoftware(dependency.Id))
			}
		}
	}

	return updater, nil
}
