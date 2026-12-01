// Package server builds the MCP server and is the one place tools are
// registered. To add a tool, create a package under tools/ and call its
// registration function from New.
package server

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/philosowaffle/go-mcp-template/internal/elicit"
	"github.com/philosowaffle/go-mcp-template/internal/skillsfs"
	skillfiles "github.com/philosowaffle/go-mcp-template/skills"
	"github.com/philosowaffle/go-mcp-template/tools/example"
)

// Name identifies this server to MCP clients, names the binary and image,
// and is advertised as the protected-resource name when auth is on.
const Name = "go-mcp-template"

// EnvPrefix starts every variable the server reads: <EnvPrefix>_ADDR,
// <EnvPrefix>_LOG_LEVEL, <EnvPrefix>_OIDC_*.
const EnvPrefix = "GO_MCP_TEMPLATE"

// Version and Commit are set at build time with
//
//	-ldflags "-X <module>/internal/server.Version=v1.2.3
//	          -X <module>/internal/server.Commit=abc1234"
//
// by the Taskfile, Dockerfile and release workflow. Version is reported to MCP
// clients as serverInfo.version.
var (
	Version = "dev"
	Commit  = "unknown"
)

// instructions tells the client what the tools are for and how to use them
// together. Replace it with this server's own.
const instructions = `An example server. echo returns the text it is given; confirm_echo asks the user first.`

// New builds the MCP server with every tool and skill registered. Skills come
// from the embedded skills/ folder; New panics if one is malformed, which
// TestListSkills catches before it ships, or if <EnvPrefix>_ELICIT_KEY is set
// but too short.
func New() *mcp.Server {
	catalog, err := skillsfs.Load(skillfiles.FS)
	if err != nil {
		panic(err)
	}
	// Setting Capabilities replaces the SDK's default (logging only), so keep
	// logging here as before. Tools and resources are added as they're
	// registered.
	caps := &mcp.ServerCapabilities{
		Logging: &mcp.LoggingCapabilities{}, //nolint:staticcheck // SDK default kept; deprecated by SEP-2577 but still served
	}
	catalog.Advertise(caps)

	s := mcp.NewServer(&mcp.Implementation{Name: Name, Version: Version}, &mcp.ServerOptions{
		Instructions: instructions,
		Capabilities: caps,
	})

	// gate asks the user before a tool acts (internal/elicit). Its key comes
	// from <EnvPrefix>_ELICIT_KEY, or is random when unset.
	gate, err := elicit.FromEnv(EnvPrefix)
	if err != nil {
		panic(err)
	}

	example.AddTools(s, gate)

	if err := catalog.Register(s); err != nil {
		panic(err)
	}
	return s
}
