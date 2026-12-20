use thiserror::Error;

#[derive(Debug, Error)]
pub enum PluginError {
    #[error("Cancelled")]
    Cancelled,

    #[error("JSON payload error: {0}")]
    JsonPayload(#[from] serde_json::Error),

    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("payload to large")]
    PayloadTooLarge,

    #[error("socket path error: {0}")]
    SocketPath(String),

    #[error("socket connection error: {0}")]
    SocketConnection(String),

    #[error("Connection has not been established")]
    ConnectionNotEstablished,

    #[error("invalid payload: {0}")]
    InvalidPayload(String),

    #[error("invalid metadata: {0}")]
    InvalidMetadata(String),

    #[error("handshake failed: {0}")]
    HandshakeFailed(String),

    #[error("unexpected event received: {0}")]
    UnexpectedEvent(String),

    #[error("incorrect tool args")]
    IncorrectToolArgs,

    // Wraps the error string returned by a tool callback so it reaches
    // the host verbatim as the tool call error.
    #[error("{0}")]
    ToolFailed(String),
}
