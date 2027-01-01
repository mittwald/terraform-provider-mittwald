package appresource

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
	. "github.com/onsi/gomega"
)

func testDatabaseModel(id, userID string, purpose types.String) DatabaseModel {
	return DatabaseModel{
		ID:      types.StringValue(id),
		Kind:    types.StringValue("mysql"),
		UserID:  types.StringValue(userID),
		Purpose: purpose,
	}
}

func TestToLinkRequestIgnoresConfiguredPurpose(t *testing.T) {
	for name, purpose := range map[string]types.String{
		"not configured": types.StringNull(),
		"primary":        types.StringValue("primary"),
		"custom":         types.StringValue("custom"),
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			database := testDatabaseModel("database-id", "user-id", purpose)

			request := database.ToLinkRequest("app-id")

			g.Expect(request.AppInstallationID).To(Equal("app-id"))
			g.Expect(request.Body.DatabaseId).To(Equal("database-id"))
			g.Expect(request.Body.DatabaseUserIds).To(Equal(map[string]string{"admin": "user-id"}))
			g.Expect(request.Body.Purpose).To(Equal(appclientv2.LinkDatabaseRequestBodyPurposeCustom))
		})
	}
}

func TestDatabaseEqualsIgnoresPurpose(t *testing.T) {
	g := NewWithT(t)
	database := testDatabaseModel("database-id", "user-id", types.StringValue("primary"))
	withoutPurpose := testDatabaseModel("database-id", "user-id", types.StringNull())
	otherUser := testDatabaseModel("database-id", "other-user-id", types.StringValue("primary"))

	g.Expect(database.Equals(&withoutPurpose)).To(BeTrue())
	g.Expect(database.Equals(&otherUser)).To(BeFalse())
}

func TestKeepKnownPurposes(t *testing.T) {
	g := NewWithT(t)
	previous, diags := types.SetValueFrom(context.Background(), databaseModelAttrType, []DatabaseModel{
		testDatabaseModel("configured", "user-id", types.StringValue("primary")),
		testDatabaseModel("not-configured", "user-id", types.StringNull()),
	})
	g.Expect(diags.HasError()).To(BeFalse())

	databases := []DatabaseModel{
		testDatabaseModel("configured", "user-id", types.StringValue("custom")),
		testDatabaseModel("not-configured", "user-id", types.StringValue("custom")),
		testDatabaseModel("new", "user-id", types.StringValue("custom")),
	}
	keepKnownPurposes(databases, previous)

	g.Expect(databases[0].Purpose).To(Equal(types.StringValue("primary")))
	g.Expect(databases[1].Purpose.IsNull()).To(BeTrue())
	g.Expect(databases[2].Purpose).To(Equal(types.StringValue("custom")))
}

func TestKeepKnownPurposesWithoutPreviousDatabases(t *testing.T) {
	for name, previous := range map[string]types.Set{
		"null":    types.SetNull(databaseModelAttrType),
		"unknown": types.SetUnknown(databaseModelAttrType),
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			databases := []DatabaseModel{testDatabaseModel("database-id", "user-id", types.StringValue("primary"))}

			keepKnownPurposes(databases, previous)

			g.Expect(databases[0].Purpose).To(Equal(types.StringValue("primary")))
		})
	}
}
