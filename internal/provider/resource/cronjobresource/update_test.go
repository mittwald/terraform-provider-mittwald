package cronjobresource

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	. "github.com/onsi/gomega"
)

// TestToUpdateRequestAlwaysSendsTarget is the regression test for
// https://github.com/mittwald/terraform-provider-mittwald/issues/49:
// an update that only changes an unrelated field (here: the interval) must
// still send the target. Otherwise the API rejects the request with
// "destination is required".
func TestToUpdateRequestAlwaysSendsTarget(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()

	containerObj, containerDiags := types.ObjectValue(
		map[string]attr.Type{
			"stack_id":   types.StringType,
			"service_id": types.StringType,
		},
		map[string]attr.Value{
			"stack_id":   types.StringValue("10184af5-6716-4e82-81d7-4b1cd317d147"),
			"service_id": types.StringValue("nginx"),
		},
	)
	g.Expect(containerDiags.HasError()).To(BeFalse())

	destinationObj, destinationDiags := types.ObjectValue(
		map[string]attr.Type{
			"url":               types.StringType,
			"command":           types.ObjectType{AttrTypes: map[string]attr.Type{"interpreter": types.StringType, "path": types.StringType, "parameters": types.ListType{ElemType: types.StringType}}},
			"container_command": types.ListType{ElemType: types.StringType},
		},
		map[string]attr.Value{
			"url":               types.StringNull(),
			"command":           types.ObjectNull(map[string]attr.Type{"interpreter": types.StringType, "path": types.StringType, "parameters": types.ListType{ElemType: types.StringType}}),
			"container_command": mustListValue(t, []string{"echo", "Hello World"}),
		},
	)
	g.Expect(destinationDiags.HasError()).To(BeFalse())

	current := ResourceModel{
		ID:          types.StringValue("8d446005-e368-43e2-9681-a8f5b922fca2"),
		ProjectID:   types.StringValue("10184af5-6716-4e82-81d7-4b1cd317d147"),
		Description: types.StringValue("Demo Cronjob"),
		Interval:    types.StringValue("*/5 * * * *"),
		AppID:       types.StringNull(),
		Container:   containerObj,
		Destination: destinationObj,
		Email:       types.StringNull(),
		Timezone:    types.StringNull(),
	}

	planned := current
	planned.Interval = types.StringValue("*/10 * * * *")

	var diags diag.Diagnostics
	req := planned.ToUpdateRequest(ctx, &diags, &current)
	g.Expect(diags.HasError()).To(BeFalse())

	g.Expect(req.Body.Interval).NotTo(BeNil())
	g.Expect(*req.Body.Interval).To(Equal("*/10 * * * *"))

	g.Expect(req.Body.Target).NotTo(BeNil())
	g.Expect(req.Body.Target.AlternativeServiceTarget).NotTo(BeNil())
	g.Expect(req.Body.Target.AlternativeServiceTarget.StackId).To(Equal("10184af5-6716-4e82-81d7-4b1cd317d147"))
	g.Expect(req.Body.Target.AlternativeServiceTarget.ServiceIdentifier).To(Equal("nginx"))
	g.Expect(req.Body.Target.AlternativeServiceTarget.Command).To(Equal("echo 'Hello World'"))
	g.Expect(req.Body.Target.AlternativeAppInstallationTarget).To(BeNil())
}
