use std::time::Duration;

use plugin_sdk::{ListToolCategories, PluginClient, PluginError, client::SharedPluginClient};
use tokio_util::sync::CancellationToken;

use crate::{
    actions::{
        ClickAtTool, ClickByNameTool, ClickTextTool, ClickTool, FindElementTool, FocusTool,
        MouseMoveTool, OcrScreenTool, OpenAppTool, PressKeyTool, TypeTextTool,
    },
    list_apps_tool::ListAppTool,
    read_ui::ReadUITool,
    state::PluginState,
};

const METADATA: &'static str = include_str!("../metadata.json");

struct ComputerUsePlugin {
    client: SharedPluginClient,
    state: PluginState,
}

impl ComputerUsePlugin {
    fn new() -> Self {
        Self {
            client: PluginClient::new(),
            state: PluginState::new(),
        }
    }

    async fn start(&mut self) -> Result<(), PluginError> {
        self.client.load_metadata(METADATA)?;

        let state = self.state.clone();
        self.client.with_on_start(move |client| {
            let state = state.clone();
            async move {
                let mut categories = ListToolCategories::new();
                categories.add(
                    "computer_use",
                    "Tools that enable interactive control, reading, and use of computer interfaces",
                );
                client.handshake().await?;
                client.register_tool_categories(categories).await?;
                client
                    .register_plugin_tool(ListAppTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(ReadUITool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(ClickTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(FindElementTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(ClickByNameTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(TypeTextTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(FocusTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(MouseMoveTool::create(state.clone()))
                    .await?;
                client
                    .register_plugin_tool(OpenAppTool::create(state.clone()))
                    .await?;
                client.register_plugin_tool(PressKeyTool::create()).await?;
                client.register_plugin_tool(OcrScreenTool::create()).await?;
                client.register_plugin_tool(ClickAtTool::create()).await?;
                client.register_plugin_tool(ClickTextTool::create()).await?;
                Ok(())
            }
        });

        let cancel = CancellationToken::new();
        self.client.start(cancel).await
    }
}

#[tokio::main]
async fn main() {
    xa11y::set_default_timeout(Duration::from_secs(30));

    let mut client = ComputerUsePlugin::new();
    match client.start().await {
        Ok(_) => {}
        Err(e) => {
            eprintln!("Error: {}", e);
        }
    }
}

mod actions;
mod list_apps_tool;
mod read_ui;
mod state;
mod ui_tree;
