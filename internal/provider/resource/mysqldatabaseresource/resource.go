package mysqldatabaseresource

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/databaseclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/databasev2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiext"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providerutil"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/resource/common"
	"github.com/mittwald/terraform-provider-mittwald/internal/valueutil"
	"time"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &Resource{}
var _ resource.ResourceWithImportState = &Resource{}

func New() resource.Resource {
	return &Resource{}
}

type Resource struct {
	client mittwaldv2.Client
}

func (d *Resource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_mysql_database"
}

func (d *Resource) Schema(ctx context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	builder := common.AttributeBuilderFor("database")
	response.Schema = schema.Schema{
		MarkdownDescription: "Models a MySQL database on the mittwald plattform",

		Attributes: map[string]schema.Attribute{
			"id": builder.Id(),
			"version": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Version of the database, e.g. `5.7`. Changing this attribute upgrades the " +
					"database in place; the provider waits until the database is ready again.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Name of the database, e.g. `db-XXXXX`",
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
			"external_hostname": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "External hostname of the database; this is the hostname that you should use to connect to the database from outside the platform, if external access is enabled.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"character_settings": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"collation": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Collation of the database, e.g. `utf8mb4_general_ci`",
					},
					"character_set": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Character set of the database, e.g. `utf8mb4`",
					},
				},
			},
			"user": schema.SingleNestedAttribute{
				Required: true,
				Validators: []validator.Object{
					&mysqlPasswordValidator{},
				},
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "ID of the database user",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"name": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Name of the database user, e.g. `dbu-XXXXX`",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"description": schema.StringAttribute{
						Optional: true,
						Computed: true,
						MarkdownDescription: "Description of the database user. If omitted, the value assigned by the " +
							"platform is kept; set it to an empty string to clear it.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"password": schema.StringAttribute{
						Optional:            true,
						Sensitive:           true,
						MarkdownDescription: "Password for the database user",
						DeprecationMessage:  "This attribute is deprecated and will be removed in a future version. Use `password_wo` instead.",
					},
					"password_wo": schema.StringAttribute{
						Optional:  true,
						Sensitive: true,
						MarkdownDescription: "Password for the database user; this field is mutually exclusive with " +
							"`password` and will be used instead of it. The password is not stored in the database, " +
							"but only used to create the user. You can use the `mittwald_mysql_password` ephemeral " +
							"resource to dynamically generate a valid password.",
						WriteOnly: true,
					},
					"password_wo_version": schema.Int64Attribute{
						Optional:            true,
						MarkdownDescription: "Version of the password for the database user; this is required when using `password_wo`.",
					},
					"access_level": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "Access level for the database user, e.g. `full` or `readonly`",
					},
					"external_access": schema.BoolAttribute{
						Required:            true,
						MarkdownDescription: "Whether the database user should be accessible from outside the cluster",
					},
				},
			},
		},

		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Update: true,
				UpdateDescription: "Time to wait for an update of the database to complete, including waiting " +
					"for the database to become ready again after an in-place version upgrade. Defaults to " +
					"30 minutes; this is only an upper bound, and the update returns as soon as the database " +
					"is ready.",
			}),
		},
	}
}

func (d *Resource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	d.client = providerutil.ClientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	data := ResourceModel{}
	dataUser := MySQLDatabaseUserModel{}
	dataCharset := MySQLDatabaseCharsetModel{}
	password := types.String{}

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(data.User.As(ctx, &dataUser, basetypes.ObjectAsOptions{})...)
	resp.Diagnostics.Append(data.CharacterSettings.As(ctx, &dataCharset, basetypes.ObjectAsOptions{})...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("user").AtName("password_wo"), &password)...)

	if resp.Diagnostics.HasError() {
		return
	}

	createReq := data.ToCreateRequest(ctx, resp.Diagnostics, password)

	createRes, _, err := d.client.Database().CreateMysqlDatabase(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	dataUser.ID = types.StringValue(createRes.UserId)

	data.ID = types.StringValue(createRes.Id)
	data.User = dataUser.AsObject(ctx, resp.Diagnostics)

	resp.Diagnostics.Append(d.read(ctx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	data := ResourceModel{}

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resp.Diagnostics.Append(d.read(readCtx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *Resource) read(ctx context.Context, data *ResourceModel) (res diag.Diagnostics) {
	client := d.client.Database()

	dataUser := MySQLDatabaseUserModel{}

	if !data.User.IsNull() {
		res.Append(data.User.As(ctx, &dataUser, basetypes.ObjectAsOptions{})...)
	}

	if res.HasError() {
		return
	}

	database := providerutil.
		Try[*databasev2.MySqlDatabase](&res, "error while reading database").
		IgnoreNotFound().
		DoVal(apiutils.PollRequest(ctx, apiutils.PollOpts{}, client.GetMysqlDatabase, databaseclientv2.GetMysqlDatabaseRequest{MysqlDatabaseID: data.ID.ValueString()}))
	databaseUser := providerutil.
		Try[*databasev2.MySqlUser](&res, "error while reading database user").
		DoVal(d.findDatabaseUser(ctx, data.ID.ValueString(), &dataUser))

	if res.HasError() {
		return
	}

	res.Append(data.FromAPIModel(ctx, database, databaseUser)...)

	return
}

func (d *Resource) findDatabaseUser(ctx context.Context, databaseID string, data *MySQLDatabaseUserModel) (*databasev2.MySqlUser, error) {
	client := d.client.Database()

	// This should be the regular case, in which we can simply look up the user by ID.
	if !data.ID.IsNull() {
		return apiutils.PollRequest(ctx, apiutils.PollOpts{}, client.GetMysqlUser, databaseclientv2.GetMysqlUserRequest{MysqlUserID: data.ID.ValueString()})
	}

	// If the user ID is not set, we need to look up the user by database ID and check which one is the main user.
	databaseUserList, _, err := client.ListMysqlUsers(ctx, databaseclientv2.ListMysqlUsersRequest{MysqlDatabaseID: databaseID})
	if err != nil {
		return nil, err
	}

	for _, user := range *databaseUserList {
		if user.MainUser {
			data.ID = types.StringValue(user.Id)
			return &user, nil
		}
	}

	return nil, fmt.Errorf("could not find main user for database %s", databaseID)
}

func (d *Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	planData, planUser, planCharset := d.unpack(ctx, req.Plan, &resp.Diagnostics)
	stateData, stateUser, stateCharset := d.unpack(ctx, req.State, &resp.Diagnostics)
	password := types.String{}

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("user").AtName("password_wo"), &password)...)

	updateTimeout, diags := planData.Timeouts.Update(ctx, DefaultUpdateTimeout)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	d.updateDatabase(updateCtx, &planData, &stateData, &planCharset, &stateCharset, resp)
	d.updateUser(updateCtx, &planUser, &stateUser, password, resp)

	if resp.Diagnostics.HasError() {
		return
	}

	// The read-back deliberately uses the parent context, so that an exhausted
	// update timeout does not also fail the read and leave a stale state behind.
	resp.Diagnostics.Append(d.read(ctx, &planData)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planData)...)
}

func (d *Resource) unpack(ctx context.Context, planOrState interface {
	Get(context.Context, any) diag.Diagnostics
}, diags *diag.Diagnostics) (data ResourceModel, user MySQLDatabaseUserModel, charset MySQLDatabaseCharsetModel) {
	diags.Append(planOrState.Get(ctx, &data)...)
	diags.Append(data.User.As(ctx, &user, basetypes.ObjectAsOptions{})...)
	diags.Append(data.CharacterSettings.As(ctx, &charset, basetypes.ObjectAsOptions{})...)

	return
}

// updateDatabase sends all changed database attributes in a single PatchMysqlDatabase request.
func (d *Resource) updateDatabase(ctx context.Context, planData, stateData *ResourceModel, planCharset, stateCharset *MySQLDatabaseCharsetModel, resp *resource.UpdateResponse) {
	body := databaseclientv2.PatchMysqlDatabaseRequestBody{}
	changed := false

	if !planData.Description.Equal(stateData.Description) {
		body.Description = planData.Description.ValueStringPointer()
		changed = true
	}

	if !planCharset.AsObject(ctx, resp.Diagnostics).Equal(stateCharset.AsObject(ctx, resp.Diagnostics)) {
		body.CharacterSettings = &databasev2.CharacterSettings{
			CharacterSet: planCharset.Charset.ValueString(),
			Collation:    planCharset.Collation.ValueString(),
		}
		changed = true
	}

	if !planData.Version.Equal(stateData.Version) {
		body.Version = planData.Version.ValueStringPointer()
		changed = true
	}

	if !changed {
		return
	}

	client := apiext.NewDatabaseClient(d.client)

	providerutil.
		Try[any](&resp.Diagnostics, "error while updating database").
		DoResp(client.PatchMysqlDatabase(ctx, databaseclientv2.PatchMysqlDatabaseRequest{
			MysqlDatabaseID: planData.ID.ValueString(),
			Body:            body,
		}))

	if resp.Diagnostics.HasError() {
		return
	}

	// A version change is applied asynchronously; the database transitions
	// through intermediate states (like "migrating") until it is ready again.
	providerutil.AppendWaitError(
		&resp.Diagnostics,
		client.WaitUntilMysqlDatabaseIsReady(ctx, planData.ID.ValueString(), planData.Version.ValueString()),
		"MySQL database did not become ready in time",
		"The MySQL database "+planData.ID.ValueString()+" did not become ready in time. The update may still be "+
			"in progress; its result will be picked up by the next `terraform plan` or `terraform apply`.\n\n"+
			updateTimeoutHint,
		"error while waiting for database to become ready",
	)
}

// updateUser sends all changed database user attributes in a single UpdateMysqlUser request.
func (d *Resource) updateUser(ctx context.Context, planUser, stateUser *MySQLDatabaseUserModel, passwordWO types.String, resp *resource.UpdateResponse) {
	body := databaseclientv2.UpdateMysqlUserRequestBody{}
	changed := false

	if !planUser.Password.IsNull() {
		body.Password = planUser.Password.ValueStringPointer()
		changed = true
	}

	if !passwordWO.IsNull() && !planUser.PasswordWOVersion.Equal(stateUser.PasswordWOVersion) {
		body.Password = passwordWO.ValueStringPointer()
		changed = true
	}

	if !planUser.AccessLevel.Equal(stateUser.AccessLevel) || !planUser.ExternalAccess.Equal(stateUser.ExternalAccess) {
		accessLevel := databaseclientv2.UpdateMysqlUserRequestBodyAccessLevel(planUser.AccessLevel.ValueString())
		body.AccessLevel = &accessLevel
		body.ExternalAccess = planUser.ExternalAccess.ValueBoolPointer()
		changed = true
	}

	if description := valueutil.StringPtrOrNil(planUser.Description); description != nil && !planUser.Description.Equal(stateUser.Description) {
		body.Description = description
		changed = true
	}

	if !changed {
		return
	}

	providerutil.
		Try[any](&resp.Diagnostics, "error while updating database user").
		DoResp(d.client.Database().UpdateMysqlUser(ctx, databaseclientv2.UpdateMysqlUserRequest{
			MysqlUserID: planUser.ID.ValueString(),
			Body:        body,
		}))
}

func (d *Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() {
		tflog.Debug(ctx, "database is null, skipping deletion")
		return
	}

	providerutil.
		Try[any](&resp.Diagnostics, "error while deleting database").
		IgnoreNotFound().
		DoResp(d.client.Database().DeleteMysqlDatabase(ctx, data.ToDeleteRequest()))
}

func (d *Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
