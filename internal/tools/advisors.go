package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/percona/pmm-mcp/internal/pmm"
)

func registerAdvisors(s *mcp.Server, c *pmm.Client) {
	// list_advisors
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisors",
		Description: "List all available Percona advisors and their descriptions. Advisors are collections of health checks grouped by category (e.g. Security, Performance, Configuration).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors", url.Values{}))
	})

	// list_advisor_checks
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_advisor_checks",
		Description: "List all individual advisor checks with their names, summaries, and enabled status.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Get(ctx, "/v1/advisors/checks", url.Values{}))
	})

	// list_failed_services
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_failed_services",
		Description: "List all services that have at least one failing advisor health check. Returns a summary count of failures per service grouped by severity.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return result(c.Post(ctx, "/v1/advisors/failedServices", map[string]any{}))
	})

	// get_failed_checks
	type getFailedChecksIn struct {
		ServiceID string `json:"service_id" jsonschema:"The service ID to retrieve failed checks for."`
		PageSize  int    `json:"page_size,omitempty" jsonschema:"Number of results per page (default 50)."`
		PageIndex int    `json:"page_index,omitempty" jsonschema:"Page number for pagination (zero-based)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_failed_checks",
		Description: "Get the list of failing health check results for a specific service. Each result includes the check name, severity, description, and a remediation URL.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getFailedChecksIn) (*mcp.CallToolResult, any, error) {
		pageSize := in.PageSize
		if pageSize == 0 {
			pageSize = 50
		}
		return result(c.Post(ctx, "/v1/advisors/checks/failed", map[string]any{
			"service_id":  in.ServiceID,
			"page_params": map[string]any{"page_size": pageSize, "index": in.PageIndex},
		}))
	})
}
