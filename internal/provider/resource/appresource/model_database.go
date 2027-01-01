package appresource

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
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

// Equals reports whether both models describe the same database link. The purpose
// is ignored, since it is deprecated and cannot be changed.
func (m *DatabaseModel) Equals(other *DatabaseModel) bool {
	return m.ID.Equal(other.ID) &&
		m.Kind.Equal(other.Kind) &&
		m.UserID.Equal(other.UserID)
}

// ToLinkRequest builds the request for linking the database to an app. The
// purpose is always "custom": "primary" is reserved for databases that the
// platform creates together with an app, and cannot be unlinked.
func (m *DatabaseModel) ToLinkRequest(appInstallationID string) appclientv2.LinkDatabaseRequest {
	return appclientv2.LinkDatabaseRequest{
		AppInstallationID: appInstallationID,
		Body: appclientv2.LinkDatabaseRequestBody{
			DatabaseId:      m.ID.ValueString(),
			DatabaseUserIds: map[string]string{"admin": m.UserID.ValueString()},
			Purpose:         appclientv2.LinkDatabaseRequestBodyPurposeCustom,
		},
	}
}

// keepKnownPurposes replaces the purposes of the given databases with those from
// the previous plan or state. The purpose is deprecated and has no effect, so a
// configured value must not lead to a difference, even if the actual purpose is
// another one. Databases that were not known before keep their actual purpose.
func keepKnownPurposes(databases []DatabaseModel, previous types.Set) {
	purposes := make(map[string]types.String)

	for _, element := range previous.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			continue
		}

		id, idOK := object.Attributes()["id"].(types.String)
		purpose, purposeOK := object.Attributes()["purpose"].(types.String)
		if idOK && purposeOK && !purpose.IsUnknown() {
			purposes[id.ValueString()] = purpose
		}
	}

	for i := range databases {
		if purpose, ok := purposes[databases[i].ID.ValueString()]; ok {
			databases[i].Purpose = purpose
		}
	}
}
