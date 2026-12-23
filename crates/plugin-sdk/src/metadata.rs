use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::errors::PluginError;

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct PluginMetadata {
    #[serde(default)]
    pub package_name: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub version: String,
    #[serde(default)]
    pub api_version: String,
    #[serde(default)]
    pub author: String,
    #[serde(default)]
    pub bin: BTreeMap<String, String>,
    #[serde(default)]
    pub features: Vec<String>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub config_schema: String,
}

impl PluginMetadata {
    pub fn load(raw: &str) -> Result<Self, PluginError> {
        let metadata: Self = serde_json::from_str(raw)?;
        if metadata.package_name.trim().is_empty() {
            return Err(PluginError::InvalidMetadata(
                "plugin metadata 'package_name' is required".to_string(),
            ));
        }
        Ok(metadata)
    }

    pub fn features_string(&self) -> String {
        self.features.join(",")
    }
}
