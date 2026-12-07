package mcpmail

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/njiwa-tz/mail/internal/buildinfo"
)

// Run speaks MCP on stdin/stdout. A missing NJIWA_MAIL_URL or
// NJIWA_MAIL_API_KEY returns before the MCP handshake.
func Run(ctx context.Context) error {
	origin := strings.TrimSpace(os.Getenv("NJIWA_MAIL_URL"))
	key := strings.TrimSpace(os.Getenv("NJIWA_MAIL_API_KEY"))
	var missing []string
	if origin == "" {
		missing = append(missing, "NJIWA_MAIL_URL")
	}
	if key == "" {
		missing = append(missing, "NJIWA_MAIL_API_KEY")
	}
	if len(missing) > 0 {
		return errors.New(strings.Join(missing, " and ") + " is required")
	}
	c, err := NewClient(origin, key, nil)
	if err != nil {
		return err
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "njiwa-mail", Version: buildinfo.Version}, &mcp.ServerOptions{
		Instructions: "Forward tool calls to this instance's public /v1 API. " + rules + " " + rawRule,
	})
	Register(server, c)
	return server.Run(ctx, &mcp.StdioTransport{})
}
