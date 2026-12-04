package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"git.b4mad.industries/agentic-forges/forgejo-mcp/v3/operation/params"
	"git.b4mad.industries/agentic-forges/forgejo-mcp/v3/pkg/forgejo"
	"git.b4mad.industries/agentic-forges/forgejo-mcp/v3/pkg/log"
	"git.b4mad.industries/agentic-forges/forgejo-mcp/v3/pkg/to"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	DispatchWorkflowToolName = "dispatch_workflow"
)

var (
	DispatchWorkflowTool = mcp.NewTool(
		DispatchWorkflowToolName,
		mcp.WithDescription("Trigger a workflow run"),
		mcp.WithString("owner", mcp.Required(), mcp.Description(params.Owner)),
		mcp.WithString("repo", mcp.Required(), mcp.Description(params.Repo)),
		mcp.WithString("workflow", mcp.Required(), mcp.Description(params.Workflow)),
		mcp.WithString("ref", mcp.Required(), mcp.Description(params.Ref)),
		mcp.WithString("inputs", mcp.Description(params.Inputs)),
		mcp.WithTitleAnnotation("Dispatch workflow"),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	)
)

func RegisterTool(s *server.MCPServer) {
	s.AddTool(DispatchWorkflowTool, DispatchWorkflowFn)
	s.AddTool(ListWorkflowRunsTool, ListWorkflowRunsFn)
	s.AddTool(GetWorkflowRunTool, GetWorkflowRunFn)
	s.AddTool(ListActionRunJobsTool, ListActionRunJobsFn)
	s.AddTool(GetActionJobLogsTool, GetActionJobLogsFn)
	s.AddTool(CancelWorkflowRunTool, CancelWorkflowRunFn)
	s.AddTool(DeleteWorkflowRunTool, DeleteWorkflowRunFn)
	s.AddTool(ListActionRunArtifactsTool, ListActionRunArtifactsFn)
	s.AddTool(GetActionArtifactTool, GetActionArtifactFn)
	s.AddTool(ListRepoActionSecretsTool, ListRepoActionSecretsFn)
	s.AddTool(CreateOrUpdateRepoActionSecretTool, CreateOrUpdateRepoActionSecretFn)
	s.AddTool(DeleteRepoActionSecretTool, DeleteRepoActionSecretFn)
	s.AddTool(ListOrgActionSecretsTool, ListOrgActionSecretsFn)
	s.AddTool(CreateOrUpdateOrgActionSecretTool, CreateOrUpdateOrgActionSecretFn)
	s.AddTool(DeleteOrgActionSecretTool, DeleteOrgActionSecretFn)
	s.AddTool(ListActionVariablesTool, ListActionVariablesFn)
	s.AddTool(GetActionVariableTool, GetActionVariableFn)
	s.AddTool(CreateActionVariableTool, CreateActionVariableFn)
	s.AddTool(UpdateActionVariableTool, UpdateActionVariableFn)
	s.AddTool(DeleteActionVariableTool, DeleteActionVariableFn)
}

func DispatchWorkflowFn(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debugf("Called DispatchWorkflowFn")

	owner, ok := req.GetArguments()["owner"].(string)
	if !ok || owner == "" {
		return to.ErrorResult(errors.New("owner is required"))
	}
	repo, ok := req.GetArguments()["repo"].(string)
	if !ok || repo == "" {
		return to.ErrorResult(errors.New("repo is required"))
	}
	workflow, ok := req.GetArguments()["workflow"].(string)
	if !ok || workflow == "" {
		return to.ErrorResult(errors.New("workflow is required"))
	}
	ref, ok := req.GetArguments()["ref"].(string)
	if !ok || ref == "" {
		return to.ErrorResult(errors.New("ref is required"))
	}

	// Parse optional inputs JSON
	var inputs map[string]string
	if inputsJSON, ok := req.GetArguments()["inputs"].(string); ok && inputsJSON != "" {
		if err := json.Unmarshal([]byte(inputsJSON), &inputs); err != nil {
			return to.ErrorResult(fmt.Errorf(`invalid inputs JSON: %w (expected format: {"key": "value"})`, err))
		}
	}

	opt := forgejo_sdk.DispatchWorkflowOption{
		Ref:    ref,
		Inputs: inputs,
	}

	client, err := forgejo.Client(ctx)
	if err != nil {
		return to.ErrorResult(err)
	}
	_, _, err = client.DispatchRepoWorkflow(owner, repo, workflow, opt)
	if err != nil {
		return to.ErrorResult(fmt.Errorf("failed to dispatch workflow: %w", err))
	}

	result := fmt.Sprintf("Workflow dispatched successfully!\n  Workflow: %s\n  Ref: %s\n  URL: %s/%s/%s/actions",
		workflow, ref, forgejo.GetBaseURL(), owner, repo)

	return to.TextResult(result)
}
