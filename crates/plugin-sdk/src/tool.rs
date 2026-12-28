use std::{collections::HashMap, sync::Arc};

use schemars::JsonSchema;
use serde::{Serialize, de::DeserializeOwned};

use crate::errors::PluginError;

pub trait PluginTool: Send + Sync {
    fn name(&self) -> &str;
    fn description(&self) -> &str;
    fn args_schema(&self) -> String;
    fn categories(&self) -> &[String];
    fn execute(&self, args: &str) -> Result<String, PluginError>;
}

type ToolHandler = dyn Fn(&str) -> Result<serde_json::Value, PluginError> + Send + Sync;

struct BoxedTool {
    name: String,
    description: String,
    categories: Vec<String>,
    schema: String,
    handler: Box<ToolHandler>,
}

impl PluginTool for BoxedTool {
    fn name(&self) -> &str {
        &self.name
    }

    fn description(&self) -> &str {
        &self.description
    }

    fn args_schema(&self) -> String {
        self.schema.clone()
    }

    fn categories(&self) -> &[String] {
        &self.categories
    }

    fn execute(&self, args: &str) -> Result<String, PluginError> {
        let value = (self.handler)(args)?;
        serde_json::to_string(&value).map_err(PluginError::JsonPayload)
    }
}

pub type SharedTool = Arc<dyn PluginTool>;

/// Ordered set of tool categories (name → description) to register with
/// Nagare. Build it with `add` / `edit` / `remove`, then pass it straight
/// to `register_tool_categories`.
#[derive(Debug, Clone, Default)]
pub struct ListToolCategories {
    entries: Vec<(String, String)>,
}

impl ListToolCategories {
    pub fn new() -> Self {
        Self::default()
    }

    /// Add a category, or replace its description if it already exists.
    pub fn add(&mut self, name: impl Into<String>, description: impl Into<String>) -> &mut Self {
        let name = name.into();
        let description = description.into();
        if let Some((_, existing)) = self.entries.iter_mut().find(|(n, _)| n == &name) {
            *existing = description;
        } else {
            self.entries.push((name, description));
        }
        self
    }

    /// Update the description of an existing category.
    /// Returns `false` when the category is not in the list.
    pub fn edit(&mut self, name: &str, description: impl Into<String>) -> bool {
        if let Some((_, existing)) = self.entries.iter_mut().find(|(n, _)| n == name) {
            *existing = description.into();
            true
        } else {
            false
        }
    }

    /// Remove a category by name. Returns `true` when one was removed.
    pub fn remove(&mut self, name: &str) -> bool {
        if let Some(index) = self.entries.iter().position(|(n, _)| n == name) {
            self.entries.remove(index);
            true
        } else {
            false
        }
    }

    pub fn get(&self, name: &str) -> Option<&str> {
        self.entries
            .iter()
            .find(|(n, _)| n == name)
            .map(|(_, description)| description.as_str())
    }

    pub fn contains(&self, name: &str) -> bool {
        self.entries.iter().any(|(n, _)| n == name)
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    pub fn iter(&self) -> impl Iterator<Item = (&String, &String)> {
        self.entries
            .iter()
            .map(|(name, description)| (name, description))
    }

    pub fn into_map(self) -> HashMap<String, String> {
        self.entries.into_iter().collect()
    }

    pub fn to_map(&self) -> HashMap<String, String> {
        self.entries.iter().cloned().collect()
    }
}

impl FromIterator<(String, String)> for ListToolCategories {
    fn from_iter<I: IntoIterator<Item = (String, String)>>(iter: I) -> Self {
        let mut list = Self::new();
        for (name, description) in iter {
            list.add(name, description);
        }
        list
    }
}

impl<'a> FromIterator<(&'a str, &'a str)> for ListToolCategories {
    fn from_iter<I: IntoIterator<Item = (&'a str, &'a str)>>(iter: I) -> Self {
        let mut list = Self::new();
        for (name, description) in iter {
            list.add(name, description);
        }
        list
    }
}

fn strip_schema_meta(value: &mut serde_json::Value) {
    match value {
        serde_json::Value::Object(map) => {
            map.remove("$id");
            map.remove("$schema");
            for child in map.values_mut() {
                strip_schema_meta(child);
            }
        }
        serde_json::Value::Array(items) => {
            for item in items {
                strip_schema_meta(item);
            }
        }
        _ => {}
    }
}

/// Port of Go `DefineTool[I, O]`: build a tool from a typed callback.
///
/// The input type determines the JSON schema sent to Nagare as `args`;
/// the callback receives the deserialized args and returns a typed
/// result or an error string, which is sent back to Nagare verbatim as
/// the tool call error. Successful results are serialized back to JSON.
pub fn define_tool<I, O, F>(
    name: impl Into<String>,
    description: impl Into<String>,
    callback: F,
    categories: Vec<String>,
) -> SharedTool
where
    I: DeserializeOwned + JsonSchema,
    O: Serialize,
    F: Fn(I) -> Result<O, String> + Send + Sync + 'static,
{
    let schema = {
        let mut value = serde_json::to_value(schemars::schema_for!(I))
            .unwrap_or_else(|_| serde_json::json!({}));
        strip_schema_meta(&mut value);
        serde_json::to_string(&value).unwrap_or_else(|_| "{}".to_string())
    };

    Arc::new(BoxedTool {
        name: name.into(),
        description: description.into(),
        categories,
        schema,
        handler: Box::new(move |raw: &str| {
            let args: I = serde_json::from_str(raw).map_err(|_| PluginError::IncorrectToolArgs)?;
            let result = callback(args).map_err(PluginError::ToolFailed)?;
            serde_json::to_value(result).map_err(PluginError::JsonPayload)
        }),
    })
}

#[cfg(test)]
mod tests {
    use super::ListToolCategories;

    #[test]
    fn add_edit_remove_roundtrip() {
        let mut categories = ListToolCategories::new();
        assert!(categories.is_empty());

        categories
            .add("greeting", "Greeting tools")
            .add("weather", "Weather tools");
        assert_eq!(categories.len(), 2);
        assert_eq!(categories.get("greeting"), Some("Greeting tools"));
        assert!(categories.contains("weather"));

        // add on an existing name replaces the description in place
        categories.add("greeting", "Say hello");
        assert_eq!(categories.len(), 2);
        assert_eq!(categories.get("greeting"), Some("Say hello"));

        assert!(categories.edit("weather", "Forecast tools"));
        assert_eq!(categories.get("weather"), Some("Forecast tools"));
        assert!(!categories.edit("missing", "Nope"));

        assert!(categories.remove("greeting"));
        assert!(!categories.remove("greeting"));
        assert_eq!(categories.len(), 1);

        let map = categories.into_map();
        assert_eq!(
            map.get("weather").map(String::as_str),
            Some("Forecast tools")
        );
    }
}
