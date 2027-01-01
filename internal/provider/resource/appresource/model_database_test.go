package appresource

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
	. "github.com/onsi/gomega"
)

func testDatabaseModel(userID, purpose string) DatabaseModel {
	return DatabaseModel{
		ID:      types.StringValue("database-id"),
		Kind:    types.StringValue("mysql"),
		UserID:  types.StringValue(userID),
		Purpose: types.StringValue(purpose),
	}
}

func TestToLinkRequestUsesConfiguredPurpose(t *testing.T) {
	g := NewWithT(t)
	database := testDatabaseModel("user-id", "custom")

	request := database.ToLinkRequest("app-id")

	g.Expect(request.AppInstallationID).To(Equal("app-id"))
	g.Expect(request.Body.DatabaseId).To(Equal("database-id"))
	g.Expect(request.Body.DatabaseUserIds).To(Equal(map[string]string{"admin": "user-id"}))
	g.Expect(request.Body.Purpose).To(Equal(appclientv2.LinkDatabaseRequestBodyPurposeCustom))
}

func TestCanBeRelinkedAsOnlyWhenPurposeChanges(t *testing.T) {
	g := NewWithT(t)
	primary := testDatabaseModel("user-id", "primary")
	custom := testDatabaseModel("user-id", "custom")
	otherUser := testDatabaseModel("other-user-id", "primary")

	g.Expect(primary.CanBeRelinkedAs(&custom)).To(BeTrue())
	g.Expect(primary.CanBeRelinkedAs(&primary)).To(BeFalse())
	g.Expect(primary.CanBeRelinkedAs(&otherUser)).To(BeFalse())
}

func TestValidateDatabasePurposes(t *testing.T) {
	databases := func(purpose types.String) types.Set {
		return types.SetValueMust(databaseModelAttrType, []attr.Value{
			types.ObjectValueMust(databaseModelAttrType.AttrTypes, map[string]attr.Value{
				"id":      types.StringUnknown(),
				"kind":    types.StringValue("mysql"),
				"user_id": types.StringUnknown(),
				"purpose": purpose,
			}),
		})
	}

	for name, tt := range map[string]struct {
		app       types.String
		databases types.Set
		warnings  int
	}{
		"custom app with primary database":  {types.StringValue("php"), databases(types.StringValue("primary")), 1},
		"custom app with custom database":   {types.StringValue("php"), databases(types.StringValue("custom")), 0},
		"custom app with unknown purpose":   {types.StringValue("php"), databases(types.StringUnknown()), 0},
		"custom app without databases":      {types.StringValue("php"), types.SetNull(databaseModelAttrType), 0},
		"custom app with unknown databases": {types.StringValue("php"), types.SetUnknown(databaseModelAttrType), 0},
		"managed app with primary database": {types.StringValue("wordpress"), databases(types.StringValue("primary")), 0},
		"unknown app with primary database": {types.StringUnknown(), databases(types.StringValue("primary")), 0},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			model := ResourceModel{App: tt.app, Databases: tt.databases}

			diags := model.validateDatabasePurposes()

			g.Expect(diags.HasError()).To(BeFalse())
			g.Expect(diags.WarningsCount()).To(Equal(tt.warnings))
		})
	}
}
