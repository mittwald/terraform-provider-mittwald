package appresource

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
)

var databaseModelAttrType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":      types.StringType,
		"kind":    types.StringType,
		"user_id": types.StringType,
		"purpose": types.StringType,
	},
}

type DatabaseModel struct {
	ID      types.String `tfsdk:"id"`
	Kind    types.String `tfsdk:"kind"`
	UserID  types.String `tfsdk:"user_id"`
	Purpose types.String `tfsdk:"purpose"`
}

func (m *DatabaseModel) Equals(other *DatabaseModel) bool {
	return m.ID.Equal(other.ID) &&
		m.Kind.Equal(other.Kind) &&
		m.UserID.Equal(other.UserID) &&
		m.Purpose.Equal(other.Purpose)
}

// CanBeRelinkedAs reports whether the link can be changed by linking the
// database again, without unlinking it first. This is the case when the purpose
// changes; the API replaces the existing link then. Unlinking is not an option,
// since the API refuses to unlink primary databases.
func (m *DatabaseModel) CanBeRelinkedAs(other *DatabaseModel) bool {
	return m.ID.Equal(other.ID) &&
		m.Kind.Equal(other.Kind) &&
		!m.Purpose.Equal(other.Purpose)
}

func (m *DatabaseModel) ToLinkRequest(appInstallationID string) appclientv2.LinkDatabaseRequest {
	return appclientv2.LinkDatabaseRequest{
		AppInstallationID: appInstallationID,
		Body: appclientv2.LinkDatabaseRequestBody{
			DatabaseId:      m.ID.ValueString(),
			DatabaseUserIds: map[string]string{"admin": m.UserID.ValueString()},
			Purpose:         appclientv2.LinkDatabaseRequestBodyPurpose(m.Purpose.ValueString()),
		},
	}
}

// appsWithoutPrimaryDatabase are the custom apps, for which a database should
// never be linked with the purpose "primary".
var appsWithoutPrimaryDatabase = map[string]struct{}{
	"static":     {},
	"php":        {},
	"php-worker": {},
	"node":       {},
	"python":     {},
}

func (m *ResourceModel) validateDatabasePurposes() (res diag.Diagnostics) {
	if _, ok := appsWithoutPrimaryDatabase[m.App.ValueString()]; !ok {
		return
	}

	for _, element := range m.Databases.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}

		if purpose, ok := object.Attributes()["purpose"].(types.String); ok && purpose.ValueString() == string(appclientv2.LinkDatabaseRequestBodyPurposePrimary) {
			res.AddAttributeWarning(
				path.Root("databases"),
				"custom apps do not have a primary database",
				fmt.Sprintf("The app %q is a custom app, which does not have a primary database. A database that is linked with the purpose \"primary\" cannot be unlinked in mStudio. Use the purpose \"custom\" instead.", m.App.ValueString()),
			)
			return
		}
	}

	return
}
