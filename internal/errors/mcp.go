package apperrors

var (
	ErrMcpServerNotFound     = NewError("MCP server not found", 404)
	ErrMcpServerInvalid      = NewError("Invalid MCP server configuration", 400)
	ErrMcpConnectFailed      = NewError("Cannot connect to MCP server at this time", 400)
	ErrMcpDisconnectFailed   = NewError("Cannot disconnect from MCP server at this time", 400)
	ErrMcpListToolsFailed    = NewError("Cannot list MCP tools at this time", 400)
	ErrMcpCallFailed         = NewError("Cannot call MCP tool at this time", 400)
	ErrMcpToolDenied         = NewError("MCP tool call denied by approval policy", 403)
	ErrMcpServerDisconnected = NewError("MCP server is not connected", 409)
)
