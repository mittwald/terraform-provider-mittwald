package redisdatabaseresource

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/databaseclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/databasev2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiext"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providerutil"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/resource/common"
	"time"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &Resource{}
var _ resource.ResourceWithImportState = &Resource{}

func New() resource.Resource {
	return &Resource{}
}

// Resource defines the resource implementation.
type Resource struct {
	client mittwaldv2.Client
}

func (r *Resource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_redis_database"
}

func (r *Resource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	builder := common.AttributeBuilderFor("redis_database")
	resp.Schema = schema.Schema{
		MarkdownDescription: "Models a Redis database on the mittwald plattform",

		Attributes: map[string]schema.Attribute{
			"id": builder.Id(),
			"version": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Version of the database, e.g. `7.0`. Changing this attribute upgrades the " +
					"database in place; the provider waits until the database is ready again.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Name of the database, e.g. `redis_XXXXX`",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id":  builder.ProjectId(),
			"description": builder.Description(),
			"hostname": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Hostname of the database; this is the hostname that you should use within the platform to connect to the database.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"port": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Port the database listens on",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"configuration": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"additional_flags": schema.ListAttribute{
						Description: "Additional command-line flags that should be passed to the Redis container",
						ElementType: types.StringType,
						Optional:    true,
					},
					"max_memory_mb": schema.Int64Attribute{
						MarkdownDescription: "The database's maximum memory in MiB",
						Optional:            true,
					},
					"max_memory_policy": schema.StringAttribute{
						MarkdownDescription: "The database's key eviction policy. See the Redis documentation on key evictions for more information.",
						Optional:            true,
					},
					"persistent": schema.BoolAttribute{
						MarkdownDescription: "Enable persistent storage for this database",
						Optional:            true,
					},
				},
			},
		},

		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Update: true,
				UpdateDescription: "Time to wait for an update of the database to complete, including waiting " +
					"for the database to become ready again after an in-place version upgrade or configuration " +
					"change. Defaults to 30 minutes; this is only an upper bound, and the update returns as soon " +
					"as the database is ready.",
			}),
		},
	}
}

func (r *Resource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ClientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (r *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceModel

	client := r.client.Database()

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	databaseResponse := providerutil.
		Try[*databaseclientv2.CreateRedisDatabaseResponse](&resp.Diagnostics, "error while creating database").
		DoValResp(client.CreateRedisDatabase(
			ctx,
			data.ToCreateRequest(ctx, &resp.Diagnostics),
		))

	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(databaseResponse.Id)

	resp.Diagnostics.Append(r.read(ctx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resp.Diagnostics.Append(r.read(readCtx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Resource) read(ctx context.Context, data *ResourceModel) (res diag.Diagnostics) {
	client := r.client.Database()

	database := providerutil.
		Try[*databasev2.RedisDatabase](&res, "error while reading database").
		IgnoreNotFound().
		DoVal(apiutils.PollRequest(ctx, apiutils.PollOpts{}, client.GetRedisDatabase, databaseclientv2.GetRedisDatabaseRequest{RedisDatabaseID: data.ID.ValueString()}))

	if res.HasError() {
		return
	}

	res.Append(data.FromAPIModel(ctx, database)...)

	return
}

func (r *Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var dataPlan, dataState ResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &dataPlan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &dataState)...)

	updateTimeout, diags := dataPlan.Timeouts.Update(ctx, DefaultUpdateTimeout)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	r.updateDatabase(updateCtx, &dataPlan, &dataState, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &dataPlan)...)
}

// updateDatabase sends all changed database attributes in a single
// PatchRedisDatabase request and waits for the database to become ready again.
func (r *Resource) updateDatabase(ctx context.Context, dataPlan, dataState *ResourceModel, diags *diag.Diagnostics) {
	patchReq, changed := dataPlan.ToPatchRequest(ctx, dataState, diags)
	if !changed || diags.HasError() {
		return
	}

	client := apiext.NewDatabaseClient(r.client)

	providerutil.
		Try[any](diags, "error while updating database").
		DoResp(client.PatchRedisDatabase(ctx, patchReq))

	if diags.HasError() {
		return
	}

	// A version change is applied asynchronously; the database transitions
	// through intermediate states (like "migrating") until it is ready again.
	providerutil.AppendWaitError(
		diags,
		client.WaitUntilRedisDatabaseIsReady(ctx, dataPlan.ID.ValueString(), dataPlan.Version.ValueString()),
		"Redis database did not become ready in time",
		"The Redis database "+dataPlan.ID.ValueString()+" did not become ready in time. The update may still be "+
			"in progress; its result will be picked up by the next `terraform plan` or `terraform apply`.\n\n"+
			updateTimeoutHint,
		"error while waiting for database to become ready",
	)
}

func (r *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	providerutil.
		Try[any](&resp.Diagnostics, "error while deleting database").
		IgnoreNotFound().
		DoResp(r.client.Database().DeleteRedisDatabase(ctx, data.ToDeleteRequest()))
}

func (r *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
