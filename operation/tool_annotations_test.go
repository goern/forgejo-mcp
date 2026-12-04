// SPDX-License-Identifier: GPL-3.0-or-later

package operation_test

import (
	"strings"
	"testing"

	"git.b4mad.industries/agentic-forges/forgejo-mcp/v3/operation"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Every tool's annotation classification, kept as explicit golden lists so
// each read-only / mutating / destructive decision is reviewed in the diff.
// A new tool must be added to exactly one of the three class lists (and to
// wantMutatingIdempotent if replaying it with the same arguments is a no-op).
// How to classify: see the "Tool Annotations Are Required" rubric in
// DEVELOPER.md, then mirror the class's hint values on the tool itself.
var (
	wantReadOnly = []string{
		"check_notifications",
		"check_org_membership",
		"download_comment_attachment",
		"download_issue_attachment",
		"download_release_attachment",
		"get_action_artifact",
		"get_action_job_logs",
		"get_action_variable",
		"get_branch_protection",
		"get_comment_attachment",
		"get_commit_statuses",
		"get_file_content",
		"get_forgejo_mcp_server_version",
		"get_issue_attachment",
		"get_issue_by_index",
		"get_issue_comment",
		"get_latest_release",
		"get_milestone",
		"get_my_user_info",
		"get_notification_thread",
		"get_org",
		"get_org_label",
		"get_package",
		"get_pull_request_by_index",
		"get_pull_request_diff",
		"get_pull_review",
		"get_release_attachment",
		"get_release_by_id",
		"get_release_by_tag",
		"get_repo",
		"get_repo_hook",
		"get_repo_label",
		"get_repo_tree",
		"get_wiki_page",
		"get_wiki_revisions",
		"get_workflow_run",
		"list_action_run_artifacts",
		"list_action_run_jobs",
		"list_action_variables",
		"list_branch_protections",
		"list_branches",
		"list_comment_attachments",
		"list_issue_attachments",
		"list_issue_comments",
		"list_issue_dependencies",
		"list_issue_dependents",
		"list_issue_tracked_times",
		"list_my_orgs",
		"list_my_repos",
		"list_my_stopwatches",
		"list_my_tracked_times",
		"list_org_action_secrets",
		"list_org_labels",
		"list_org_members",
		"list_org_teams",
		"list_package_files",
		"list_packages",
		"list_pull_request_files",
		"list_pull_review_comments",
		"list_pull_reviews",
		"list_release_attachments",
		"list_releases",
		"list_repo_action_secrets",
		"list_repo_commits",
		"list_repo_contents",
		"list_repo_hooks",
		"list_repo_issues",
		"list_repo_labels",
		"list_repo_milestones",
		"list_repo_notifications",
		"list_repo_pull_requests",
		"list_repo_topics",
		"list_repo_tracked_times",
		"list_user_orgs",
		"list_wiki_pages",
		"list_workflow_runs",
		"search_issues",
		"search_org_teams",
		"search_repos",
		"search_users",
	}
	wantMutating = []string{
		"add_issue_dependency",
		"add_issue_labels",
		"add_issue_time",
		"add_repo_topic",
		"add_team_member",
		"add_team_repo",
		"cancel_workflow_run",
		"create_branch",
		"create_branch_protection",
		"create_action_variable",
		"create_comment_attachment",
		"create_file",
		"create_issue",
		"create_issue_attachment",
		"create_issue_comment",
		"create_milestone",
		"create_org",
		"create_org_label",
		"create_org_team",
		"create_pull_request",
		"create_pull_review",
		"create_release",
		"create_release_attachment",
		"create_repo",
		"create_repo_hook",
		"create_repo_label",
		"create_review_requests",
		"create_wiki_page",
		"dismiss_pull_review",
		"dispatch_workflow",
		"edit_branch_protection",
		"edit_comment_attachment",
		"edit_issue_attachment",
		"edit_issue_comment",
		"edit_milestone",
		"edit_org",
		"edit_org_label",
		"edit_release",
		"edit_release_attachment",
		"edit_repo",
		"edit_repo_hook",
		"edit_repo_label",
		"fork_repo",
		"issue_state_change",
		"link_package",
		"mark_all_notifications_read",
		"mark_notification_read",
		"mark_repo_notifications_read",
		"start_issue_stopwatch",
		"stop_issue_stopwatch",
		"submit_pull_review",
		"test_repo_hook",
		"update_action_variable",
		"update_file",
		"update_issue",
		"update_pull_request",
		"update_wiki_page",
	}
	wantMutatingIdempotent = []string{
		"add_issue_labels",
		"add_repo_topic",
		"edit_branch_protection",
		"edit_comment_attachment",
		"edit_issue_attachment",
		"edit_issue_comment",
		"edit_milestone",
		"edit_org",
		"edit_org_label",
		"edit_release",
		"edit_release_attachment",
		"edit_repo",
		"edit_repo_hook",
		"edit_repo_label",
		"issue_state_change",
		"mark_all_notifications_read",
		"mark_notification_read",
		"mark_repo_notifications_read",
		"update_action_variable",
		"update_issue",
		"update_pull_request",
	}
	wantDestructive = []string{
		"cancel_issue_stopwatch",
		"change_files",
		"create_or_update_org_action_secret",
		"create_or_update_repo_action_secret",
		"delete_action_variable",
		"delete_branch",
		"delete_branch_protection",
		"delete_comment_attachment",
		"delete_file",
		"delete_issue_attachment",
		"delete_issue_comment",
		"delete_issue_time_entry",
		"delete_milestone",
		"delete_org",
		"delete_org_action_secret",
		"delete_org_label",
		"delete_package",
		"delete_pull_review",
		"delete_release",
		"delete_release_attachment",
		"delete_release_by_tag",
		"delete_repo_action_secret",
		"delete_repo_hook",
		"delete_repo_label",
		"delete_repo_topic",
		"delete_review_requests",
		"delete_wiki_page",
		"delete_workflow_run",
		"merge_pull_request",
		"remove_issue_dependency",
		"remove_issue_labels",
		"remove_org_member",
		"remove_team_member",
		"remove_team_repo",
		"reset_issue_time",
		"set_repo_topics",
		"unlink_package",
	}
)

// registeredTools enumerates every tool the server exposes, keyed by name.
func registeredTools(t *testing.T) map[string]mcp.Tool {
	t.Helper()
	s := server.NewMCPServer("forgejo-mcp", "test")
	operation.RegisterTool(s)
	registered := s.ListTools()
	tools := make(map[string]mcp.Tool, len(registered))
	for name, st := range registered {
		tools[name] = st.Tool
	}
	return tools
}

// classOf maps every golden tool name to its class and fails on duplicates.
// It also pins wantMutatingIdempotent to the mutating class: an entry that
// names no golden tool (stale after a rename or removal), names a non-mutating
// tool, or duplicates an earlier entry would otherwise be silently ignored by
// TestToolAnnotationValues, which only looks the list up per registered tool.
func classOf(t *testing.T) map[string]string {
	t.Helper()
	class := make(map[string]string, len(wantReadOnly)+len(wantMutating)+len(wantDestructive))
	add := func(names []string, c string) {
		for _, n := range names {
			if prev, ok := class[n]; ok {
				t.Errorf("tool %q appears in both %s and %s golden lists", n, prev, c)
				continue
			}
			class[n] = c
		}
	}
	add(wantReadOnly, "read-only")
	add(wantMutating, "mutating")
	add(wantDestructive, "destructive")

	seen := make(map[string]bool, len(wantMutatingIdempotent))
	for _, n := range wantMutatingIdempotent {
		if seen[n] {
			t.Errorf("tool %q appears more than once in wantMutatingIdempotent", n)
		}
		seen[n] = true
		c, ok := class[n]
		if !ok {
			t.Errorf("tool %q is in wantMutatingIdempotent but in no golden list", n)
			continue
		}
		if c != "mutating" {
			t.Errorf("tool %q is in wantMutatingIdempotent but classified %s; only mutating tools may be listed there", n, c)
		}
	}
	return class
}

func hint(t *testing.T, tool, field string, b *bool) bool {
	t.Helper()
	if b == nil {
		t.Fatalf("tool %s: %s hint is not set", tool, field)
	}
	return *b
}

func containsName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// TestToolAnnotationsGolden fails when a registered tool is missing from the
// golden lists, or a golden name is not registered — new tools must be
// classified before they ship.
func TestToolAnnotationsGolden(t *testing.T) {
	tools := registeredTools(t)
	class := classOf(t)

	for name := range tools {
		if _, ok := class[name]; !ok {
			t.Errorf("registered tool %q is not in any golden list; classify it per the \"Tool Annotations Are Required\" rubric in DEVELOPER.md, add the matching With*HintAnnotation calls, then add it to the golden lists here", name)
		}
	}
	for name := range class {
		if _, ok := tools[name]; !ok {
			t.Errorf("golden tool %q is classified but not registered", name)
		}
	}
}

// TestToolAnnotationValues checks that every tool carries the full set of
// hints with values matching its golden class.
func TestToolAnnotationValues(t *testing.T) {
	tools := registeredTools(t)
	class := classOf(t)

	for name, tool := range tools {
		a := tool.Annotations
		readOnly := hint(t, name, "readOnlyHint", a.ReadOnlyHint)
		destructive := hint(t, name, "destructiveHint", a.DestructiveHint)
		idempotent := hint(t, name, "idempotentHint", a.IdempotentHint)
		openWorld := hint(t, name, "openWorldHint", a.OpenWorldHint)

		if a.Title == "" {
			t.Errorf("tool %s: title annotation is empty", name)
		}
		// All tools talk to the single configured Forgejo instance.
		if openWorld {
			t.Errorf("tool %s: openWorldHint is true; every tool targets the configured instance", name)
		}

		switch class[name] {
		case "read-only":
			if !readOnly || destructive || !idempotent {
				t.Errorf("tool %s: read-only class wants readOnly=true, destructive=false, idempotent=true; got %t/%t/%t",
					name, readOnly, destructive, idempotent)
			}
		case "mutating":
			if readOnly || destructive {
				t.Errorf("tool %s: mutating class wants readOnly=false, destructive=false; got %t/%t",
					name, readOnly, destructive)
			}
			if wantIdem := containsName(wantMutatingIdempotent, name); idempotent != wantIdem {
				t.Errorf("tool %s: idempotentHint=%t but golden classification says %t", name, idempotent, wantIdem)
			}
		case "destructive":
			if readOnly || !destructive || idempotent {
				t.Errorf("tool %s: destructive class wants readOnly=false, destructive=true, idempotent=false; got %t/%t/%t",
					name, readOnly, destructive, idempotent)
			}
		default:
			t.Errorf("tool %s: not in any golden list", name)
		}
	}
}

// TestToolAnnotationPrefixes guards the naming convention: a tool whose name
// claims to be read-only (or mutating) must not contradict its hints.
func TestToolAnnotationPrefixes(t *testing.T) {
	tools := registeredTools(t)
	readOnlyPrefixes := []string{"list_", "get_", "search_", "download_", "check_"}
	mutatingPrefixes := []string{"create_", "delete_", "update_", "edit_", "add_", "remove_", "set_"}

	for name, tool := range tools {
		readOnly := hint(t, name, "readOnlyHint", tool.Annotations.ReadOnlyHint)
		for _, p := range readOnlyPrefixes {
			if strings.HasPrefix(name, p) && !readOnly {
				t.Errorf("tool %s is named like a read operation (%q prefix) but readOnlyHint is false", name, p)
			}
		}
		for _, p := range mutatingPrefixes {
			if strings.HasPrefix(name, p) && readOnly {
				t.Errorf("tool %s is named like a write operation (%q prefix) but readOnlyHint is true", name, p)
			}
		}
	}
}
