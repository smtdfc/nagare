use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct Payload {
    pub event: String,
    pub data: serde_json::Value,
    // Go frame envelope spells this `requestID`; keep the Rust field
    // name but serialize to the wire name the host actually reads.
    #[serde(rename = "requestID")]
    pub request_id: String,
}

pub mod events {
    pub const HANDSHAKE: &str = "plugin:handshake";
    pub const HANDSHAKE_SUCCESS: &str = "plugin:handshake:success";
    pub const HANDSHAKE_FAILED: &str = "plugin:handshake:failed";

    pub const REGISTER_PLUGIN_TOOL: &str = "plugin:register_plugin_tool";
    pub const REGISTER_PLUGIN_TOOL_SUCCESS: &str = "plugin:register_plugin_tool:success";
    pub const REGISTER_PLUGIN_TOOL_FAILED: &str = "plugin:register_plugin_tool:failed";

    pub const REGISTER_TOOL_CATEGORIES: &str = "plugin:register_tool_categories";
    pub const REGISTER_TOOL_CATEGORIES_SUCCESS: &str = "plugin:register_tool_categories:success";
    pub const REGISTER_TOOL_CATEGORIES_FAILED: &str = "plugin:register_tool_categories:failed";

    pub const TOOL_CALL: &str = "plugin:tool_call";
    pub const TOOL_CALL_RESULT: &str = "plugin:tool_call_result";

    pub const CONFIG_UPDATED: &str = "plugin:config_updated";
    pub const CONFIG_UPDATED_SUCCESS: &str = "plugin:config_updated:success";
    pub const CONFIG_UPDATED_FAILED: &str = "plugin:config_updated:failed";
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct HandshakePayload {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
    #[serde(rename = "packageName")]
    pub package_name: String,
    #[serde(rename = "connectCode")]
    pub connect_code: String,
}

#[derive(Serialize, Deserialize, Debug, Clone, Default)]
pub struct HandshakeSuccessPayload {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct HandshakeFailedPayload {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
    pub cause: String,
}

#[derive(Serialize, Deserialize, Debug, Clone, Default)]
pub struct PluginToolPayload {
    pub name: String,
    pub args: String,
    pub description: String,
    #[serde(default)]
    pub categories: Vec<String>,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct RegisterPluginToolPayload {
    pub tool: PluginToolPayload,
}

#[derive(Serialize, Deserialize, Debug, Clone, Default)]
pub struct RegisterPluginToolSuccessPayload {}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct RegisterPluginToolFailedPayload {
    pub cause: String,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct RegisterToolCategoriesPayload {
    pub categories: std::collections::HashMap<String, String>,
}

#[derive(Serialize, Deserialize, Debug, Clone, Default)]
pub struct RegisterToolCategoriesSuccessPayload {}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct RegisterToolCategoriesFailedPayload {
    pub cause: String,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct PluginToolCallPayload {
    pub name: String,
    pub args: String,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
pub struct PluginToolCallResultPayload {
    pub result: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub error: String,
}

#[derive(Serialize, Deserialize, Debug, Clone, Default)]
pub struct PluginConfigUpdatedPayload {
    pub version: i64,
    #[serde(rename = "changedKeys", default)]
    pub changed_keys: Vec<String>,
    #[serde(rename = "deletedSecretKeys", default)]
    pub deleted_secret_keys: Vec<String>,
    #[serde(rename = "restartRequired", default)]
    pub restart_required: bool,
}
