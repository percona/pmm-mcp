package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/percona/pmm-mcp/internal/pmm"
)

func registerServer(s *mcp.Server, c *pmm.Client) {
	// get_server_version
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_version",
		Description: "Get the PMM server version, distribution, and timestamp.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/version", url.Values{}))
	})

	// check_for_updates
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_for_updates",
		Description: "Check whether a PMM server update is available, and if so, what version.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/updates", url.Values{}))
	})

	// get_server_settings
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_settings",
		Description: "Get current PMM server configuration: data retention, telemetry, STT, etc.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/server/settings:get", map[string]any{}))
	})

	// get_server_readiness
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_server_readiness",
		Description: "Check whether the PMM server is ready to serve requests (liveness probe).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/readyz", url.Values{}))
	})

	// get_ha_status
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ha_status",
		Description: "Get the High Availability status: which node is the leader, cluster members.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/ha/status", url.Values{}))
	})

	// list_changelogs
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_changelogs",
		Description: "List PMM server changelogs / release notes available on this instance.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/server/changelogs", url.Values{}))
	})

	// list_alert_templates
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_alert_templates",
		Description: "List all alerting rule templates defined in PMM. Templates define the alert expressions, severity, and label schema that alert rules are based on.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/alerting/templates", url.Values{}))
	})

	// list_users
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_users",
		Description: "List all PMM user accounts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/users", url.Values{}))
	})

	// get_current_user
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_current_user",
		Description: "Get the details of the currently authenticated user.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/users/me", url.Values{}))
	})
}
