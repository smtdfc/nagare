use std::{
    collections::HashMap,
    env,
    future::Future,
    path::Path,
    sync::{Arc, Mutex},
};

use serde::{Serialize, de::DeserializeOwned};
use tokio::sync::mpsc;
use tokio_util::sync::CancellationToken;
use uuid::Uuid;

use crate::{
    connector::Connector,
    contracts::{
        HandshakeFailedPayload, HandshakePayload, HandshakeSuccessPayload, Payload,
        PluginConfigUpdatedPayload, PluginToolCallPayload, PluginToolCallResultPayload,
        PluginToolPayload, RegisterPluginToolFailedPayload, RegisterPluginToolPayload,
        RegisterPluginToolSuccessPayload, RegisterToolCategoriesFailedPayload,
        RegisterToolCategoriesPayload, RegisterToolCategoriesSuccessPayload, events,
    },
    errors::PluginError,
    helpers::get_data,
    metadata::PluginMetadata,
    tool::{ListToolCategories, SharedTool},
};

#[derive(Debug, Clone, Default)]
pub struct PluginConfig {
    pub socket_path: String,
    pub connect_code: String,
}

impl PluginConfig {
    pub fn resolve() -> Result<Self, PluginError> {
        let socket_path = match env::var("NAGARE_PLUGIN_SOCKET_PATH") {
            Ok(v) => v,
            Err(e) => return Err(PluginError::SocketPath(e.to_string())),
        };

        let connect_code = match env::var("NAGARE_PLUGIN_CONNECT_CODE") {
            Ok(v) => v,
            Err(e) => return Err(PluginError::SocketPath(e.to_string())),
        };

        Ok(Self {
            socket_path,
            connect_code,
        })
    }
}

pub enum ActionResult<S, F> {
    Success(S),
    Failed(F),
}

type OnStartHandler = dyn Fn(Arc<PluginClient>) -> PinBoxFuture + Send + Sync;

type OnConfigUpdatedHandler = dyn Fn(PluginConfigUpdatedPayload) + Send + Sync;

pub struct PluginClient {
    connector: Connector,
    config: Mutex<PluginConfig>,
    metadata: Mutex<Option<PluginMetadata>>,
    pending_requests: Arc<Mutex<HashMap<String, mpsc::UnboundedSender<Payload>>>>,
    tools: Arc<Mutex<Vec<SharedTool>>>,
    on_start: Arc<Mutex<Option<Box<OnStartHandler>>>>,
    on_config_updated: Arc<Mutex<Option<Arc<OnConfigUpdatedHandler>>>>,

    log_file: String,
    config_dir: String,
    data_dir: String,
}

type PinBoxFuture =
    std::pin::Pin<Box<dyn std::future::Future<Output = Result<(), PluginError>> + Send>>;

impl PluginClient {
    pub fn new() -> Arc<Self> {
        Arc::new(Self {
            connector: Connector::new(),
            config: Mutex::new(PluginConfig::default()),
            metadata: Mutex::new(None),
            pending_requests: Arc::new(Mutex::new(HashMap::new())),
            tools: Arc::new(Mutex::new(Vec::new())),
            on_start: Arc::new(Mutex::new(None)),
            on_config_updated: Arc::new(Mutex::new(None)),
            log_file: env::var("NAGARE_PLUGIN_LOG_FILE").unwrap_or_default(),
            config_dir: env::var("NAGARE_PLUGIN_CONFIG_DIR").unwrap_or_default(),
            data_dir: env::var("NAGARE_PLUGIN_DATA_DIR").unwrap_or_default(),
        })
    }

    pub fn with_on_start<F, Fut>(self: &Arc<Self>, on_start: F) -> Arc<Self>
    where
        F: Fn(Arc<PluginClient>) -> Fut + Send + Sync + 'static,
        Fut: Future<Output = Result<(), PluginError>> + Send + 'static,
    {
        let zelf = self.clone();
        let on_start = Arc::new(on_start);
        let wrapped: Box<OnStartHandler> = Box::new(move |client: Arc<PluginClient>| {
            let on_start = on_start.clone();
            Box::pin(async move { on_start(client).await })
        });
        *zelf.on_start.lock().unwrap() = Some(wrapped);
        zelf
    }

    pub fn with_on_config_updated<F>(self: &Arc<Self>, handler: F) -> Arc<Self>
    where
        F: Fn(PluginConfigUpdatedPayload) + Send + Sync + 'static,
    {
        *self.on_config_updated.lock().unwrap() = Some(Arc::new(handler));
        self.clone()
    }

    async fn handle_config_updated(self: &Arc<Self>, payload: Payload) {
        let update: PluginConfigUpdatedPayload = match get_data(&payload) {
            Ok(update) => update,
            Err(_) => return,
        };
        let handler = self.on_config_updated.lock().unwrap().clone();
        let Some(handler) = handler else {
            return;
        };
        let _ = tokio::task::spawn_blocking(move || handler(update)).await;
    }

    pub fn config_dir(&self) -> &str {
        &self.config_dir
    }

    pub fn data_dir(&self) -> &str {
        &self.data_dir
    }

    pub fn log_file(&self) -> &str {
        &self.log_file
    }

    pub fn load_config(&self) -> Result<HashMap<String, serde_json::Value>, PluginError> {
        let mut config = self.read_config_map("config.json")?;
        let secrets = self.read_config_map("secrets.json")?;
        config.extend(secrets);
        Ok(config)
    }

    pub fn get_secret(&self, key: &str) -> Result<Option<String>, PluginError> {
        let secrets = self.read_config_map("secrets.json")?;
        Ok(secrets
            .get(key)
            .and_then(|value| value.as_str().map(str::to_owned)))
    }

    fn read_config_map(
        &self,
        name: &str,
    ) -> Result<HashMap<String, serde_json::Value>, PluginError> {
        if self.config_dir.is_empty() {
            return Ok(HashMap::new());
        }
        let path = Path::new(&self.config_dir).join(name);
        let data = match std::fs::read(&path) {
            Ok(data) => data,
            Err(err) if err.kind() == std::io::ErrorKind::NotFound => {
                return Ok(HashMap::new());
            }
            Err(err) => return Err(PluginError::Io(err)),
        };
        if data.is_empty() {
            return Ok(HashMap::new());
        }
        serde_json::from_slice(&data).map_err(PluginError::JsonPayload)
    }

    pub fn load_metadata(&self, raw: &str) -> Result<(), PluginError> {
        *self.metadata.lock().unwrap() = Some(PluginMetadata::load(raw)?);
        Ok(())
    }

    pub fn metadata(&self) -> Option<PluginMetadata> {
        self.metadata.lock().unwrap().clone()
    }

    async fn call_on_start(self: &Arc<Self>) -> Result<(), PluginError> {
        let callback = {
            let guard = self.on_start.lock().unwrap();
            guard.as_ref().map(|f| f(self.clone()))
        };
        match callback {
            Some(future) => future.await,
            None => Ok(()),
        }
    }

    pub async fn send_and_wait<S, F2, P>(
        &self,
        event: &str,
        payload: P,
        failed_event: &str,
        success_event: &str,
    ) -> Result<ActionResult<S, F2>, PluginError>
    where
        S: DeserializeOwned,
        F2: DeserializeOwned,
        P: Serialize,
    {
        let request_id = Uuid::new_v4().to_string();
        let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();

        {
            let mut pending = self.pending_requests.lock().unwrap();
            pending.insert(request_id.clone(), tx);
        }

        let send_result = self.connector.send(event, payload, &request_id).await;
        if let Err(err) = send_result {
            let mut pending = self.pending_requests.lock().unwrap();
            pending.remove(&request_id);
            return Err(err);
        }

        let response = rx.recv().await;
        {
            let mut pending = self.pending_requests.lock().unwrap();
            pending.remove(&request_id);
        }

        let response = response.ok_or(PluginError::Cancelled)?;
        if response.event == failed_event {
            let failed: F2 = get_data(&response)?;
            return Ok(ActionResult::Failed(failed));
        }
        if !success_event.is_empty() && response.event == success_event {
            let success: S = get_data(&response)?;
            return Ok(ActionResult::Success(success));
        }
        Err(PluginError::UnexpectedEvent(response.event))
    }

    pub async fn handshake(&self) -> Result<(), PluginError> {
        let package_name = self
            .metadata
            .lock()
            .unwrap()
            .as_ref()
            .map(|m| m.package_name.clone())
            .unwrap_or_default();
        let payload = HandshakePayload {
            id: String::new(),
            package_name,
            connect_code: self.config.lock().unwrap().connect_code.clone(),
        };

        let result: ActionResult<HandshakeSuccessPayload, HandshakeFailedPayload> = self
            .send_and_wait(
                events::HANDSHAKE,
                payload,
                events::HANDSHAKE_FAILED,
                events::HANDSHAKE_SUCCESS,
            )
            .await?;

        match result {
            ActionResult::Success(_) => Ok(()),
            ActionResult::Failed(failed) => Err(PluginError::HandshakeFailed(failed.cause)),
        }
    }

    pub async fn register_plugin_tool(&self, tool: SharedTool) -> Result<(), PluginError> {
        let payload = RegisterPluginToolPayload {
            tool: PluginToolPayload {
                name: tool.name().to_string(),
                args: tool.args_schema(),
                description: tool.description().to_string(),
                categories: tool.categories().to_vec(),
            },
        };

        let result: ActionResult<
            RegisterPluginToolSuccessPayload,
            RegisterPluginToolFailedPayload,
        > = self
            .send_and_wait(
                events::REGISTER_PLUGIN_TOOL,
                payload,
                events::REGISTER_PLUGIN_TOOL_FAILED,
                events::REGISTER_PLUGIN_TOOL_SUCCESS,
            )
            .await?;

        match result {
            ActionResult::Success(_) => {
                self.tools.lock().unwrap().push(tool);
                Ok(())
            }
            ActionResult::Failed(failed) => Err(PluginError::HandshakeFailed(failed.cause)),
        }
    }

    pub async fn register_tool_categories(
        &self,
        categories: ListToolCategories,
    ) -> Result<(), PluginError> {
        let payload = RegisterToolCategoriesPayload {
            categories: categories.into_map(),
        };

        let result: ActionResult<
            RegisterToolCategoriesSuccessPayload,
            RegisterToolCategoriesFailedPayload,
        > = self
            .send_and_wait(
                events::REGISTER_TOOL_CATEGORIES,
                payload,
                events::REGISTER_TOOL_CATEGORIES_FAILED,
                events::REGISTER_TOOL_CATEGORIES_SUCCESS,
            )
            .await?;

        match result {
            ActionResult::Success(_) => Ok(()),
            ActionResult::Failed(failed) => Err(PluginError::HandshakeFailed(failed.cause)),
        }
    }

    async fn handle_plugin_tool_call(self: &Arc<Self>, payload: Payload) {
        let request_id = payload.request_id.clone();
        let call: PluginToolCallPayload = match get_data(&payload) {
            Ok(call) => call,
            Err(err) => {
                let _ = self
                    .send_tool_call_result(&request_id, "", &err.to_string())
                    .await;
                return;
            }
        };

        let tool = self
            .tools
            .lock()
            .unwrap()
            .iter()
            .find(|tool| tool.name() == call.name)
            .cloned();

        let Some(tool) = tool else {
            let _ = self
                .send_tool_call_result(
                    &request_id,
                    "",
                    &format!("plugin tool {:?} is not registered", call.name),
                )
                .await;
            return;
        };

        // Tool callbacks are synchronous; keep them off the async runtime
        // workers (and off the read pump) so one slow call cannot stall
        // dispatching other frames.
        let result = tokio::task::spawn_blocking(move || tool.execute(&call.args)).await;
        let (result, error) = match result {
            Ok(Ok(result)) => (result, String::new()),
            Ok(Err(err)) => (String::new(), err.to_string()),
            Err(err) => (String::new(), err.to_string()),
        };
        let _ = self
            .send_tool_call_result(&request_id, &result, &error)
            .await;
    }

    async fn send_tool_call_result(
        &self,
        request_id: &str,
        result: &str,
        error: &str,
    ) -> Result<(), PluginError> {
        self.connector
            .send(
                events::TOOL_CALL_RESULT,
                PluginToolCallResultPayload {
                    result: result.to_owned(),
                    error: error.to_owned(),
                },
                request_id,
            )
            .await
    }

    pub fn tools(&self) -> Vec<SharedTool> {
        self.tools.lock().unwrap().clone()
    }

    pub async fn start(self: &Arc<Self>, cancel: CancellationToken) -> Result<(), PluginError> {
        let config = PluginConfig::resolve()?;
        *self.config.lock().unwrap() = config.clone();
        let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();
        self.connector.connect(&config.socket_path, tx).await?;

        let pending = self.pending_requests.clone();
        let client = self.clone();
        let pump = tokio::spawn(async move {
            while let Some(payload) = rx.recv().await {
                if payload.event == events::TOOL_CALL {
                    let handler_client = client.clone();
                    tokio::spawn(
                        async move { handler_client.handle_plugin_tool_call(payload).await },
                    );
                } else if payload.event == events::CONFIG_UPDATED {
                    let handler_client = client.clone();
                    tokio::spawn(
                        async move { handler_client.handle_config_updated(payload).await },
                    );
                } else {
                    dispatch_to_pending(&pending, payload);
                }
            }
        });

        if let Err(err) = self.call_on_start().await {
            pump.abort();
            let _ = self.connector.close().await;
            return Err(err);
        }

        match self.connector.wait(&cancel).await {
            Ok(()) => {}
            Err(PluginError::Cancelled) => {}
            Err(err) => {
                pump.abort();
                let _ = self.connector.close().await;
                return Err(err);
            }
        }

        pump.abort();
        self.connector.close().await?;
        Ok(())
    }
}

pub type SharedPluginClient = Arc<PluginClient>;
fn dispatch_to_pending(
    pending_requests: &Arc<Mutex<HashMap<String, mpsc::UnboundedSender<Payload>>>>,
    payload: Payload,
) {
    match payload.event.as_str() {
        events::HANDSHAKE_SUCCESS
        | events::HANDSHAKE_FAILED
        | events::REGISTER_PLUGIN_TOOL_SUCCESS
        | events::REGISTER_PLUGIN_TOOL_FAILED
        | events::REGISTER_TOOL_CATEGORIES_SUCCESS
        | events::REGISTER_TOOL_CATEGORIES_FAILED => {
            let pending = pending_requests.lock().unwrap();
            if let Some(tx) = pending.get(&payload.request_id) {
                let _ = tx.send(payload);
            }
        }
        _ => {}
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use interprocess::local_socket::{
        GenericFilePath, ListenerOptions, ToFsName, tokio::prelude::*,
    };
    use tokio::io::AsyncWriteExt;

    use super::*;
    use crate::frame::{read_frame, write_frame};

    async fn serve_handshake(listener: interprocess::local_socket::tokio::Listener, succeed: bool) {
        let mut stream = match listener.accept().await {
            Ok(s) => s,
            Err(_) => return,
        };
        let raw = match read_frame(&mut stream).await {
            Ok(r) => r,
            Err(_) => return,
        };
        let payload: Payload = match serde_json::from_slice(&raw) {
            Ok(p) => p,
            Err(_) => return,
        };
        assert_eq!(payload.event, events::HANDSHAKE);
        let data: serde_json::Value = payload.data.clone();
        assert!(
            data.get("packageName").is_some(),
            "handshake must send packageName: {data}"
        );
        assert!(
            data.get("connectCode").is_some(),
            "handshake must send connectCode: {data}"
        );

        let (event, data) = if succeed {
            (events::HANDSHAKE_SUCCESS, serde_json::json!({}))
        } else {
            (
                events::HANDSHAKE_FAILED,
                serde_json::json!({ "cause": "bad connect code" }),
            )
        };
        let response = Payload {
            event: event.to_string(),
            data,
            request_id: payload.request_id.clone(),
        };
        let bytes = serde_json::to_vec(&response).unwrap();
        let _ = write_frame(&mut stream, &bytes).await;
        let _ = stream.flush().await;
        tokio::time::sleep(Duration::from_millis(50)).await;
    }

    #[tokio::test]
    async fn handshake_success_and_failure() {
        for succeed in [true, false] {
            let dir = std::env::temp_dir();
            let path = dir.join(format!("nagare-plugin-test-{}.sock", Uuid::new_v4()));
            let path_str = path.to_string_lossy().into_owned();

            let opts = ListenerOptions::new()
                .name(path_str.as_str().to_fs_name::<GenericFilePath>().unwrap());
            let listener = opts.create_tokio().unwrap();
            let server = tokio::spawn(serve_handshake(listener, succeed));

            let client = PluginClient::new();
            client.load_metadata(
                r#"{"package_name":"nagare.plugin.test","name":"Test","version":"0.1.0","api_version":"1","author":"test","bin":{},"features":["chat"]}"#,
            )
            .unwrap();
            *client.config.lock().unwrap() = PluginConfig {
                socket_path: path_str.clone(),
                connect_code: "code-123".to_string(),
            };

            let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();
            // Route connector output through the same dispatch the
            // start pump uses.
            let pending = client.pending_requests.clone();
            let pump = tokio::spawn(async move {
                while let Some(payload) = rx.recv().await {
                    dispatch_to_pending(&pending, payload);
                }
            });
            client.connector.connect(&path_str, tx).await.unwrap();

            let result = client.handshake().await;
            if succeed {
                assert!(
                    result.is_ok(),
                    "handshake should succeed: {:?}",
                    result.err()
                );
            } else {
                assert!(result.is_err());
            }

            pump.abort();
            let _ = client.connector.close().await;
            let _ = server.await;
            let _ = std::fs::remove_file(&path);
        }
    }
    async fn serve_one_response(
        listener: interprocess::local_socket::tokio::Listener,
        expect_event: &'static str,
        succeed: bool,
    ) -> serde_json::Value {
        let mut stream = match listener.accept().await {
            Ok(s) => s,
            Err(_) => return serde_json::Value::Null,
        };
        let raw = match read_frame(&mut stream).await {
            Ok(r) => r,
            Err(_) => return serde_json::Value::Null,
        };
        let payload: Payload = match serde_json::from_slice(&raw) {
            Ok(p) => p,
            Err(_) => return serde_json::Value::Null,
        };
        assert_eq!(payload.event, expect_event);
        let data = payload.data.clone();

        let (event, body) = if succeed {
            (format!("{expect_event}:success"), serde_json::json!({}))
        } else {
            (
                format!("{expect_event}:failed"),
                serde_json::json!({ "cause": "rejected by host" }),
            )
        };
        let response = Payload {
            event,
            data: body,
            request_id: payload.request_id.clone(),
        };
        let bytes = serde_json::to_vec(&response).unwrap();
        let _ = write_frame(&mut stream, &bytes).await;
        let _ = stream.flush().await;
        tokio::time::sleep(Duration::from_millis(50)).await;
        data
    }

    #[derive(serde::Deserialize, schemars::JsonSchema)]
    struct GreetArgs {
        name: String,
    }

    #[tokio::test]
    async fn register_tool_and_categories_roundtrip() {
        use crate::tool::define_tool;

        for succeed in [true, false] {
            let dir = std::env::temp_dir();
            let path = dir.join(format!("nagare-plugin-tools-{}.sock", Uuid::new_v4()));
            let path_str = path.to_string_lossy().into_owned();

            let opts = ListenerOptions::new()
                .name(path_str.as_str().to_fs_name::<GenericFilePath>().unwrap());
            let listener = opts.create_tokio().unwrap();
            let server = tokio::spawn(serve_one_response(
                listener,
                events::REGISTER_PLUGIN_TOOL,
                succeed,
            ));

            let client = PluginClient::new();
            *client.config.lock().unwrap() = PluginConfig {
                socket_path: path_str.clone(),
                connect_code: "code-123".to_string(),
            };

            let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();
            let pending = client.pending_requests.clone();
            let pump = tokio::spawn(async move {
                while let Some(payload) = rx.recv().await {
                    dispatch_to_pending(&pending, payload);
                }
            });
            client.connector.connect(&path_str, tx).await.unwrap();

            let tool = define_tool(
                "greet_tool",
                "Greet someone",
                |args: GreetArgs| -> Result<serde_json::Value, String> {
                    Ok(serde_json::json!({ "message": format!("Hello, {}!", args.name) }))
                },
                vec!["greeting".to_string()],
            );
            assert!(tool.args_schema().contains("\"name\""));

            let result = client.register_plugin_tool(tool.clone()).await;
            let seen = server.await.unwrap();
            assert_eq!(seen["tool"]["name"], "greet_tool");
            assert_eq!(seen["tool"]["categories"][0], "greeting");
            assert!(seen["tool"]["args"].as_str().unwrap().contains("\"name\""));

            if succeed {
                assert!(
                    result.is_ok(),
                    "register should succeed: {:?}",
                    result.err()
                );
                assert_eq!(client.tools().len(), 1);
                assert_eq!(client.tools()[0].name(), "greet_tool");
            } else {
                assert!(result.is_err());
                assert!(client.tools().is_empty());
            }

            pump.abort();
            let _ = client.connector.close().await;
            let _ = std::fs::remove_file(&path);
        }
    }

    #[tokio::test]
    async fn register_categories_roundtrip() {
        let dir = std::env::temp_dir();
        let path = dir.join(format!("nagare-plugin-cats-{}.sock", Uuid::new_v4()));
        let path_str = path.to_string_lossy().into_owned();

        let opts =
            ListenerOptions::new().name(path_str.as_str().to_fs_name::<GenericFilePath>().unwrap());
        let listener = opts.create_tokio().unwrap();
        let server = tokio::spawn(serve_one_response(
            listener,
            events::REGISTER_TOOL_CATEGORIES,
            true,
        ));

        let client = PluginClient::new();
        *client.config.lock().unwrap() = PluginConfig {
            socket_path: path_str.clone(),
            connect_code: "code-123".to_string(),
        };

        let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();
        let pending = client.pending_requests.clone();
        let pump = tokio::spawn(async move {
            while let Some(payload) = rx.recv().await {
                dispatch_to_pending(&pending, payload);
            }
        });
        client.connector.connect(&path_str, tx).await.unwrap();

        let mut categories = ListToolCategories::new();
        categories.add("greeting", "Greeting tools");
        let result = client.register_tool_categories(categories).await;
        assert!(
            result.is_ok(),
            "register categories should succeed: {:?}",
            result.err()
        );

        let seen = server.await.unwrap();
        assert_eq!(seen["categories"]["greeting"], "Greeting tools");

        pump.abort();
        let _ = client.connector.close().await;
        let _ = std::fs::remove_file(&path);
    }
}

#[cfg(all(test, unix))]
mod unix_interop_tests {
    use std::time::Duration;

    use tokio::io::{AsyncReadExt, AsyncWriteExt};
    use tokio::net::UnixListener;

    use super::*;
    use crate::frame::write_frame;

    #[tokio::test]
    async fn handshake_against_plain_unix_listener() {
        // Mirror Go's net.Listen("unix", path): a filesystem socket, not
        // an abstract-namespace one. Regression test for ECONNREFUSED
        // caused by GenericNamespaced mapping paths to abstract sockets.
        let dir = std::env::temp_dir();
        let path = dir.join(format!("nagare-plugin-unix-{}.sock", Uuid::new_v4()));
        let path_str = path.to_string_lossy().into_owned();

        let listener = UnixListener::bind(&path).unwrap();
        let server = tokio::spawn(async move {
            let (mut stream, _) = listener.accept().await.unwrap();
            let mut len_buf = [0u8; 4];
            stream.read_exact(&mut len_buf).await.unwrap();
            let len = u32::from_be_bytes(len_buf) as usize;
            let mut buf = vec![0u8; len];
            stream.read_exact(&mut buf).await.unwrap();
            let payload: Payload = serde_json::from_slice(&buf).unwrap();
            assert_eq!(payload.event, events::HANDSHAKE);
            let response = Payload {
                event: events::HANDSHAKE_SUCCESS.to_string(),
                data: serde_json::json!({}),
                request_id: payload.request_id.clone(),
            };
            let bytes = serde_json::to_vec(&response).unwrap();
            write_frame(&mut stream, &bytes).await.unwrap();
            let _ = stream.flush().await;
            tokio::time::sleep(Duration::from_millis(50)).await;
        });

        let client = PluginClient::new();
        client
            .load_metadata(
                r#"{"package_name":"nagare.plugin.test","name":"Test","version":"0.1.0","api_version":"1","author":"test","bin":{},"features":["chat"]}"#,
            )
            .unwrap();
        *client.config.lock().unwrap() = PluginConfig {
            socket_path: path_str.clone(),
            connect_code: "code-123".to_string(),
        };

        let (tx, mut rx) = mpsc::unbounded_channel::<Payload>();
        let pending = client.pending_requests.clone();
        let pump = tokio::spawn(async move {
            while let Some(payload) = rx.recv().await {
                dispatch_to_pending(&pending, payload);
            }
        });
        client.connector.connect(&path_str, tx).await.unwrap();

        let result = client.handshake().await;
        assert!(
            result.is_ok(),
            "handshake against plain unix listener failed: {:?}",
            result.err()
        );

        pump.abort();
        let _ = client.connector.close().await;
        let _ = server.await;
        let _ = std::fs::remove_file(&path);
    }
}
