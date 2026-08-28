package tools

import (
	"context"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/percona/pmm-mcp/internal/pmm"
)

func registerRTA(s *mcp.Server, c *pmm.Client) {
	// list_running_queries — currently executing queries snapshot.
	type listRunningQueriesIn struct {
		ServiceIDs []string `json:"service_ids,omitempty" jsonschema:"Restrict to these service IDs. Omit to search all RTA-enabled services."`
		Limit      int      `json:"limit,omitempty" jsonschema:"Maximum number of queries to return."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_running_queries",
		Description: "List queries currently executing on RTA-enabled services (PMM's Real-Time Analytics). Snapshot of live activity, not historical.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listRunningQueriesIn) (*mcp.CallToolResult, any, error) {
		body := map[string]any{}
		if len(in.ServiceIDs) > 0 {
			body["service_ids"] = in.ServiceIDs
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		return result(c.Post(ctx, "/v1/realtimeanalytics/queries:search", body))
	})

	// list_rta_services — services that support Real-Time Analytics.
	type listRTAServicesIn struct {
		ServiceType string `json:"service_type,omitempty" jsonschema:"Filter to a service type (SERVICE_TYPE_MYSQL_SERVICE, SERVICE_TYPE_POSTGRESQL_SERVICE, …)."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_rta_services",
		Description: "List services that are compatible with PMM's Real-Time Analytics feature.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listRTAServicesIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.ServiceType != "" {
			q.Set("service_type", in.ServiceType)
		}
		return result(c.Get(ctx, "/v1/realtimeanalytics/services", q))
	})

	// list_rta_sessions — active RTA sessions.
	type listRTASessionsIn struct {
		ClusterName string `json:"cluster_name,omitempty" jsonschema:"Optional cluster name filter."`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_rta_sessions",
		Description: "List active Real-Time Analytics capture sessions.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listRTASessionsIn) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if in.ClusterName != "" {
			q.Set("cluster_name", in.ClusterName)
		}
		return result(c.Get(ctx, "/v1/realtimeanalytics/sessions", q))
	})
}
