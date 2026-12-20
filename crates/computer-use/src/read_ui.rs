use plugin_sdk::{SharedTool, define_tool};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};

use crate::state::PluginState;

#[derive(Deserialize, JsonSchema)]
struct ReadUIArgs {
    /// Application name
    app_name: String,
}

#[derive(Serialize)]
struct ReadUIResult {
    app_name: String,
    tree: Vec<serde_json::Value>,
}

pub struct ReadUITool;

impl ReadUITool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_read_ui",
            "Read the accessibility UI tree of a listed app as nested JSON. Each node has id (use it as ref_id for click/type/focus), role, name, advertised actions (e.g. press, select, toggle, focus) and children. Call computer_use_list_apps first.",
            move |args: ReadUIArgs| -> Result<ReadUIResult, String> {
                let result = state.with_app_mut(&args.app_name, |app| {
                    app.ensure_ui_tree()?;
                    Ok::<Vec<serde_json::Value>, String>(app.tree.roots_json())
                });
                let app_name = args.app_name.clone();
                match result {
                    Some(Ok(tree)) => Ok(ReadUIResult { app_name, tree }),
                    Some(Err(err)) => Err(err),
                    None => {
                        Err("App not found. You must call computer_use_list_apps first".to_owned())
                    }
                }
            },
            vec!["computer_use".to_owned()],
        )
    }
}
