package appresource

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/appv2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiext"
	. "github.com/onsi/gomega"
)

// fakeAppClient implements the parts of apiext.AppClient needed by
// ToUpdateUpdaters; all other methods panic if called.
type fakeAppClient struct {
	apiext.AppClient
	versions []appv2.AppVersion
}

func (f *fakeAppClient) ListAppversions(_ context.Context, _ appclientv2.ListAppversionsRequest, _ ...func(req *http.Request) error) (*[]appv2.AppVersion, *http.Response, error) {
	return &f.versions, nil, nil
}

func testAppModels() (plan ResourceModel, current ResourceModel) {
	current = ResourceModel{
		ID:             types.StringValue("installation-id"),
		ShortID:        types.StringValue("ai-000000"),
		ProjectID:      types.StringValue("project-id"),
		App:            types.StringValue("wordpress"),
		Version:        types.StringValue("6.4"),
		VersionCurrent: types.StringValue("6.4"),
		Description:    types.StringValue("some app"),
		DocumentRoot:   types.StringNull(),
		UpdatePolicy:   types.StringValue("patchLevel"),
		UserInputs:     types.MapNull(types.StringType),
		Dependencies:   types.MapNull(dependencyType),
	}

	plan = current

	plan.Version = types.StringValue("6.5")
	plan.UserInputs = types.MapValueMust(types.StringType, map[string]attr.Value{
		"foo": types.StringValue("bar"),
	})

	return
}

func TestToUpdateUpdatersSendsVersionAndUserInputs(t *testing.T) {
	g := NewWithT(t)

	plan, current := testAppModels()

	appClient := &fakeAppClient{versions: []appv2.AppVersion{
		{Id: "version-id-6.4", InternalVersion: "6.4", ExternalVersion: "6.4.0"},
		{Id: "version-id-6.5", InternalVersion: "6.5", ExternalVersion: "6.5.0"},
	}}

	var d diag.Diagnostics
	updaters := plan.ToUpdateUpdaters(context.Background(), &d, &current, appClient)

	g.Expect(d.HasError()).To(BeFalse())

	var body appclientv2.PatchAppinstallationRequestBody
	for _, updater := range updaters {
		updater.Apply(&body)
	}

	g.Expect(body.AppVersionId).To(HaveValue(Equal("version-id-6.5")))
	g.Expect(body.UserInputs).To(HaveLen(1))
	g.Expect(body.UserInputs[0].Name).To(Equal("foo"))
	g.Expect(body.UserInputs[0].Value).To(Equal("bar"))

	// Unchanged attributes must not be resent.
	g.Expect(body.Description).To(BeNil())
	g.Expect(body.CustomDocumentRoot).To(BeNil())
	g.Expect(body.UpdatePolicy).To(BeNil())
	g.Expect(body.SystemSoftware).To(BeNil())
}

func TestToUpdateUpdatersVersionNotFound(t *testing.T) {
	g := NewWithT(t)

	plan, current := testAppModels()

	appClient := &fakeAppClient{versions: []appv2.AppVersion{
		{Id: "version-id-6.4", InternalVersion: "6.4", ExternalVersion: "6.4.0"},
	}}

	var d diag.Diagnostics
	updaters := plan.ToUpdateUpdaters(context.Background(), &d, &current, appClient)

	g.Expect(d).To(HaveLen(1))
	g.Expect(d[0].Summary()).To(ContainSubstring("error while resolving the app version"))

	// A failed version resolution must not leave a nil updater in the chain.
	for _, updater := range updaters {
		g.Expect(updater).ToNot(BeNil())
	}
}
