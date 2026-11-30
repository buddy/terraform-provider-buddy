package resource

import (
	"context"
	"fmt"
	"github.com/buddy/api-go-sdk/buddy"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"terraform-provider-buddy/buddy/util"
)

var (
	_ resource.Resource                = &variableSshKeyResource{}
	_ resource.ResourceWithConfigure   = &variableSshKeyResource{}
	_ resource.ResourceWithImportState = &variableSshKeyResource{}
)

func NewVariableSshResource() resource.Resource {
	return &variableSshKeyResource{}
}

type variableSshKeyResource struct {
	client *buddy.Client
}

type variableSshKeyResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Domain         types.String `tfsdk:"domain"`
	Key            types.String `tfsdk:"key"`
	Value          types.String `tfsdk:"value"`
	FilePlace      types.String `tfsdk:"file_place"`
	FilePath       types.String `tfsdk:"file_path"`
	FileChmod      types.String `tfsdk:"file_chmod"`
	ProjectName    types.String `tfsdk:"project_name"`
	PipelineId     types.Int64  `tfsdk:"pipeline_id"`
	ActionId       types.Int64  `tfsdk:"action_id"`
	EnvironmentId  types.String `tfsdk:"environment_id"`
	SandboxId      types.String `tfsdk:"sandbox_id"`
	Settable       types.Bool   `tfsdk:"settable"`
	Description    types.String `tfsdk:"description"`
	Note           types.String `tfsdk:"note"`
	AgentNote      types.String `tfsdk:"agent_note"`
	VariableId     types.Int64  `tfsdk:"variable_id"`
	ValueProcessed types.String `tfsdk:"value_processed"`
	Encrypted      types.Bool   `tfsdk:"encrypted"`
	Checksum       types.String `tfsdk:"checksum"`
	KeyFingerprint types.String `tfsdk:"key_fingerprint"`
	PublicValue    types.String `tfsdk:"public_value"`

	Disabled             types.Bool   `tfsdk:"disabled"`
	PipelinesAccessLevel types.String `tfsdk:"pipelines_access_level"`
	SandboxesAccessLevel types.String `tfsdk:"sandboxes_access_level"`
	AllowedPipeline      types.Set    `tfsdk:"allowed_pipeline"`
	AllowedSandboxes     types.Set    `tfsdk:"allowed_sandboxes"`
	AllowedEnvironments  types.Set    `tfsdk:"allowed_environments"`
}

func (r *variableSshKeyResourceModel) loadAPI(domain string, variable *buddy.Variable) {
	r.ID = types.StringValue(util.ComposeDoubleId(domain, strconv.Itoa(variable.Id)))
	r.Domain = types.StringValue(domain)
	r.Key = types.StringValue(variable.Key)
	r.FilePlace = types.StringValue(variable.FilePlace)
	r.FilePath = types.StringValue(variable.FilePath)
	r.FileChmod = types.StringValue(variable.FileChmod)
	r.Settable = types.BoolValue(variable.Settable)
	r.Description = types.StringValue(variable.Note)
	r.Note = types.StringValue(variable.Note)
	r.AgentNote = types.StringValue(variable.AgentNote)
	r.VariableId = types.Int64Value(int64(variable.Id))
	r.ValueProcessed = types.StringValue(variable.Value)
	r.Encrypted = types.BoolValue(variable.Encrypted)
	r.Checksum = types.StringValue(variable.Checksum)
	r.KeyFingerprint = types.StringValue(variable.KeyFingerprint)
	r.PublicValue = types.StringValue(variable.PublicValue)
	r.Disabled = types.BoolValue(variable.Disabled)
	r.PipelinesAccessLevel = types.StringValue(variable.PipelinesAccessLevel)
	r.SandboxesAccessLevel = types.StringValue(variable.SandboxesAccessLevel)
	r.AllowedEnvironments = util.AllowedEnvironmentsApiToModel(util.VariableAllowedEnvironments(variable.AllowedEnvironments))
	if variable.Project != nil {
		r.ProjectName = types.StringValue(variable.Project.Name)
	} else {
		r.ProjectName = types.StringNull()
	}
	if variable.Pipeline != nil {
		r.PipelineId = types.Int64Value(int64(variable.Pipeline.Id))
	} else {
		r.PipelineId = types.Int64Null()
	}
	if variable.Action != nil {
		r.ActionId = types.Int64Value(int64(variable.Action.Id))
	} else {
		r.ActionId = types.Int64Null()
	}
	if variable.Environment != nil {
		r.EnvironmentId = types.StringValue(variable.Environment.Id)
	} else {
		r.EnvironmentId = types.StringNull()
	}
	if variable.Sandbox != nil {
		r.SandboxId = types.StringValue(variable.Sandbox.Id)
	} else {
		r.SandboxId = types.StringNull()
	}
}

func (r *variableSshKeyResourceModel) decomposeId() (string, int, error) {
	domain, vid, err := util.DecomposeDoubleId(r.ID.ValueString())
	if err != nil {
		return "", 0, err
	}
	variableId, err := strconv.Atoi(vid)
	if err != nil {
		return "", 0, err
	}
	return domain, variableId, nil
}

// applyCommonOps fills in the fields that behave the same on create and update. The scope
// fields are left out on purpose - the API rejects any attempt to change them on update.
func (r *variableSshKeyResourceModel) applyCommonOps(ctx context.Context, ops *buddy.VariableOps) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.Note.IsNull() && !r.Note.IsUnknown() {
		ops.Note = r.Note.ValueStringPointer()
	} else if !r.Description.IsNull() && !r.Description.IsUnknown() {
		ops.Note = r.Description.ValueStringPointer()
	}
	if !r.AgentNote.IsNull() && !r.AgentNote.IsUnknown() {
		ops.AgentNote = r.AgentNote.ValueStringPointer()
	}
	if !r.Disabled.IsNull() && !r.Disabled.IsUnknown() {
		ops.Disabled = r.Disabled.ValueBoolPointer()
	}
	if !r.PipelinesAccessLevel.IsNull() && !r.PipelinesAccessLevel.IsUnknown() {
		ops.PipelinesAccessLevel = r.PipelinesAccessLevel.ValueStringPointer()
	}
	if !r.SandboxesAccessLevel.IsNull() && !r.SandboxesAccessLevel.IsUnknown() {
		ops.SandboxesAccessLevel = r.SandboxesAccessLevel.ValueStringPointer()
	}
	if !r.AllowedPipeline.IsNull() && !r.AllowedPipeline.IsUnknown() {
		pips, d := util.VariableAllowedPipelinesModelToApi(ctx, &r.AllowedPipeline)
		diags.Append(d...)
		ops.AllowedPipelines = pips
	} else {
		// an omitted list keeps its rules, so a removed block has to be sent as empty
		ops.AllowedPipelines = &[]*buddy.VariableAllowedPipeline{}
	}
	if !r.AllowedSandboxes.IsNull() && !r.AllowedSandboxes.IsUnknown() {
		sbs, d := util.VariableAllowedSandboxesModelToApi(ctx, &r.AllowedSandboxes)
		diags.Append(d...)
		ops.AllowedSandboxes = sbs
	} else {
		// an omitted list keeps its rules, so a removed block has to be sent as empty
		ops.AllowedSandboxes = &[]*buddy.VariableAllowedSandbox{}
	}
	if !r.AllowedEnvironments.IsNull() && !r.AllowedEnvironments.IsUnknown() {
		envs, d := util.VariableAllowedEnvironmentsModelToApi(ctx, &r.AllowedEnvironments)
		diags.Append(d...)
		ops.AllowedEnvironments = envs
	} else {
		// an omitted list keeps its rules, so a removed block has to be sent as empty
		ops.AllowedEnvironments = &[]*buddy.VariableAllowedEnvironment{}
	}
	return diags
}

func (r *variableSshKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_variable_ssh_key"
}

func (r *variableSshKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create and manage a variable of SSH key type\n\n" +
			"Workspace administrator rights are required\n\n" +
			"Token scopes required: `VARIABLE_READ`, `VARIABLE_WRITE`, `VARIABLE_MANAGE`",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The Terraform resource identifier for this item",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "The workspace's URL handle",
				Required:            true,
				Validators:          util.StringValidatorsDomain(),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "The variable's name",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "The variable's value",
				Required:            true,
				Sensitive:           true,
			},
			"file_place": schema.StringAttribute{
				MarkdownDescription: "Should the variable's be copied to an action's container in **file_path** (`CONTAINER`, `NONE`)",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						buddy.VariableSshKeyFilePlaceContainer,
						buddy.VariableSshKeyFilePlaceNone,
					),
				},
			},
			"file_path": schema.StringAttribute{
				MarkdownDescription: "The variable's path in the action's container",
				Required:            true,
			},
			"file_chmod": schema.StringAttribute{
				MarkdownDescription: "The variable's file permission in an action's container",
				Required:            true,
			},
			"project_name": schema.StringAttribute{
				MarkdownDescription: "The variable's project name",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.Expressions{
						path.MatchRoot("pipeline_id"),
						path.MatchRoot("action_id"),
						path.MatchRoot("environment_id"),
						path.MatchRoot("sandbox_id"),
					}...),
				},
			},
			"pipeline_id": schema.Int64Attribute{
				MarkdownDescription: "The variable's pipeline ID",
				Optional:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.ConflictsWith(path.Expressions{
						path.MatchRoot("project_name"),
						path.MatchRoot("action_id"),
						path.MatchRoot("environment_id"),
						path.MatchRoot("sandbox_id"),
					}...),
				},
			},
			"action_id": schema.Int64Attribute{
				MarkdownDescription: "The variable's action ID",
				Optional:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.ConflictsWith(path.Expressions{
						path.MatchRoot("project_name"),
						path.MatchRoot("pipeline_id"),
						path.MatchRoot("environment_id"),
						path.MatchRoot("sandbox_id"),
					}...),
				},
			},
			"environment_id": schema.StringAttribute{
				MarkdownDescription: "The variable's environmental ID. Set for envrionment scope",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.Expressions{
						path.MatchRoot("project_name"),
						path.MatchRoot("pipeline_id"),
						path.MatchRoot("action_id"),
						path.MatchRoot("sandbox_id"),
					}...),
				},
			},
			"sandbox_id": schema.StringAttribute{
				MarkdownDescription: "The variable's sandbox ID. Set for sandbox scope",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.Expressions{
						path.MatchRoot("project_name"),
						path.MatchRoot("pipeline_id"),
						path.MatchRoot("action_id"),
						path.MatchRoot("environment_id"),
					}...),
				},
			},
			"disabled": schema.BoolAttribute{
				MarkdownDescription: "Defines whether or not the variable is passed to a pipeline",
				Optional:            true,
				Computed:            true,
			},
			"pipelines_access_level": schema.StringAttribute{
				MarkdownDescription: "The default access level for pipelines. Only for workspace and project scope",
				Validators: []validator.String{
					stringvalidator.OneOf(buddy.VariableAccessLevelUseOnly, buddy.VariableAccessLevelDenied),
				},
				Optional: true,
				Computed: true,
			},
			"sandboxes_access_level": schema.StringAttribute{
				MarkdownDescription: "The default access level for sandboxes. Only for workspace and project scope",
				Validators: []validator.String{
					stringvalidator.OneOf(buddy.VariableAccessLevelUseOnly, buddy.VariableAccessLevelDenied),
				},
				Optional: true,
				Computed: true,
			},
			"settable": schema.BoolAttribute{
				MarkdownDescription: "Is the variable's value changeable, always false for buddy_variable_ssh_key",
				Computed:            true,
			},
			"encrypted": schema.BoolAttribute{
				MarkdownDescription: "Is the variable's value encrypted, always true for buddy_variable_ssh_key",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The variable's description",
				DeprecationMessage:  "Use note field instead",
				Optional:            true,
				Computed:            true,
				Validators:          util.StringValidatorsAlias("note"),
				PlanModifiers: []planmodifier.String{
					util.AliasPlanModifier("note"),
				},
			},
			"note": schema.StringAttribute{
				MarkdownDescription: "The variable's note",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					util.AliasPlanModifier("description"),
				},
			},
			"agent_note": schema.StringAttribute{
				MarkdownDescription: "The variable's agent note",
				Optional:            true,
				Computed:            true,
			},
			"variable_id": schema.Int64Attribute{
				MarkdownDescription: "The variable's ID",
				Computed:            true,
			},
			"value_processed": schema.StringAttribute{
				MarkdownDescription: "The variable's value, always encrypted for buddy_variable_ssh_key",
				Computed:            true,
				Sensitive:           true,
			},
			"checksum": schema.StringAttribute{
				MarkdownDescription: "The variable's checksum",
				Computed:            true,
			},
			"key_fingerprint": schema.StringAttribute{
				MarkdownDescription: "The variable's fingerprint",
				Computed:            true,
			},
			"public_value": schema.StringAttribute{
				MarkdownDescription: "The variable's public key",
				Computed:            true,
			},
		},
		Blocks: map[string]schema.Block{
			"allowed_pipeline": schema.SetNestedBlock{
				MarkdownDescription: "List of exceptions from **pipelines_access_level**. Every rule must carry the opposite access level and only one form - whole pipeline or single **action** - may be used per pipeline. Only for workspace and project scope",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"project": schema.StringAttribute{
							MarkdownDescription: "The pipeline's project name",
							Required:            true,
						},
						"pipeline": schema.StringAttribute{
							MarkdownDescription: "The pipeline's name or identifier",
							Required:            true,
						},
						"action": schema.StringAttribute{
							MarkdownDescription: "The action's identifier. Set to limit the rule to a single action",
							Optional:            true,
						},
						"access_level": schema.StringAttribute{
							MarkdownDescription: "The pipeline's access level",
							Validators: []validator.String{
								stringvalidator.OneOf(buddy.VariableAccessLevelUseOnly, buddy.VariableAccessLevelDenied),
							},
							Required: true,
						},
					},
				},
			},
			"allowed_sandboxes": schema.SetNestedBlock{
				MarkdownDescription: "List of exceptions from **sandboxes_access_level**. Every rule must carry the opposite access level. Only for workspace and project scope",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"project": schema.StringAttribute{
							MarkdownDescription: "The sandbox's project name",
							Required:            true,
						},
						"sandbox": schema.StringAttribute{
							MarkdownDescription: "The sandbox's name or identifier",
							Required:            true,
						},
						"access_level": schema.StringAttribute{
							MarkdownDescription: "The sandbox's access level",
							Validators: []validator.String{
								stringvalidator.OneOf(buddy.VariableAccessLevelUseOnly, buddy.VariableAccessLevelDenied),
							},
							Required: true,
						},
					},
				},
			},
			"allowed_environments": util.AllowedEnvironmentsBlock(
				"List of environments whose sandboxes get an exception from **sandboxes_access_level**. Every rule must carry the opposite access level and all rules for one environment the same one. A rule for a specific sandbox in `allowed_sandboxes` takes precedence over an environment rule. `sandboxes_access_level` cannot change while the variable has environment rules - remove them in a separate apply first. Only for workspace and project scope",
				"The access level for the environment's sandboxes. Allowed: `USE_ONLY`, `DENIED`",
				buddy.VariableAccessLevelUseOnly, buddy.VariableAccessLevelDenied,
			),
		},
	}
}

func (r *variableSshKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*buddy.Client)
}

func (r *variableSshKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *variableSshKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain := data.Domain.ValueString()
	typ := buddy.VariableTypeSshKey
	encrypted := true
	settable := false
	ops := buddy.VariableOps{
		Key:       data.Key.ValueStringPointer(),
		Value:     data.Value.ValueStringPointer(),
		Type:      &typ,
		Encrypted: &encrypted,
		Settable:  &settable,
		FilePlace: data.FilePlace.ValueStringPointer(),
		FilePath:  data.FilePath.ValueStringPointer(),
		FileChmod: data.FileChmod.ValueStringPointer(),
	}
	resp.Diagnostics.Append(data.applyCommonOps(ctx, &ops)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !data.ProjectName.IsNull() && !data.ProjectName.IsUnknown() {
		ops.Project = &buddy.VariableProject{
			Name: data.ProjectName.ValueString(),
		}
	}
	if !data.PipelineId.IsNull() && !data.PipelineId.IsUnknown() {
		ops.Pipeline = &buddy.VariablePipeline{
			Id: int(data.PipelineId.ValueInt64()),
		}
	}
	if !data.ActionId.IsNull() && !data.ActionId.IsUnknown() {
		ops.Action = &buddy.VariableAction{
			Id: int(data.ActionId.ValueInt64()),
		}
	}
	if !data.EnvironmentId.IsNull() && !data.EnvironmentId.IsUnknown() {
		ops.Environment = &buddy.VariableEnvironment{
			Id: data.EnvironmentId.ValueString(),
		}
	}
	if !data.SandboxId.IsNull() && !data.SandboxId.IsUnknown() {
		ops.Sandbox = &buddy.VariableSandbox{
			Id: data.SandboxId.ValueString(),
		}
	}
	variable, _, err := r.client.VariableService.Create(domain, &ops)
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticApiError("create variable ssh key", err))
		return
	}
	data.loadAPI(domain, variable)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *variableSshKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *variableSshKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, variableId, err := data.decomposeId()
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticDecomposeError("variable ssh key", err))
		return
	}
	variable, httpResp, err := r.client.VariableService.Get(domain, variableId)
	if err != nil {
		if util.IsResourceNotFound(httpResp, err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.Append(util.NewDiagnosticApiError("get variable ssh key", err))
		return
	}
	if variable.Type != buddy.VariableTypeSshKey {
		resp.Diagnostics.Append(util.NewDiagnosticApiError("get variable ssh key", fmt.Errorf("variable not found")))
		return
	}
	data.loadAPI(domain, variable)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *variableSshKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *variableSshKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, variableId, err := data.decomposeId()
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticDecomposeError("variable ssh key", err))
		return
	}
	encrypted := true
	settable := false
	// type is immutable on update - sending it back would only risk a 400
	ops := buddy.VariableOps{
		Value:     data.Value.ValueStringPointer(),
		Encrypted: &encrypted,
		Settable:  &settable,
		FilePlace: data.FilePlace.ValueStringPointer(),
		FilePath:  data.FilePath.ValueStringPointer(),
		FileChmod: data.FileChmod.ValueStringPointer(),
	}
	resp.Diagnostics.Append(data.applyCommonOps(ctx, &ops)...)
	if resp.Diagnostics.HasError() {
		return
	}
	variable, _, err := r.client.VariableService.Update(domain, variableId, &ops)
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticApiError("update variable ssh key", err))
		return
	}
	data.loadAPI(domain, variable)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *variableSshKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *variableSshKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, variableId, err := data.decomposeId()
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticDecomposeError("variable ssh key", err))
		return
	}
	_, err = r.client.VariableService.Delete(domain, variableId)
	if err != nil {
		resp.Diagnostics.Append(util.NewDiagnosticApiError("delete variable ssh key", err))
	}
}

func (r *variableSshKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
