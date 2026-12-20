use std::collections::HashMap;

use plugin_sdk::{SharedTool, define_tool};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};
use xa11y::{App, AppExt};

use crate::{
    state::PluginState,
    ui_tree::{AppUIData, UITree},
};

#[derive(Deserialize, JsonSchema)]
struct ListAppsArgs {}

#[derive(Serialize)]
struct ListAppsResult {
    apps: Vec<String>,
}

pub struct ListAppTool;

impl ListAppTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_list_apps",
            "List apps opening",
            move |_: ListAppsArgs| -> Result<ListAppsResult, String> {
                let apps = App::list().map_err(|e| e.to_string())?;

                let mut snapshot = HashMap::with_capacity(apps.len());
                let mut names = Vec::with_capacity(apps.len());
                for app in apps {
                    names.push(app.name.clone());
                    snapshot.insert(app.name.clone(), AppUIData::new(app, UITree::new()));
                }
                state.replace_apps(snapshot);

                Ok(ListAppsResult { apps: names })
            },
            vec!["computer_use".to_owned()],
        )
    }
}
