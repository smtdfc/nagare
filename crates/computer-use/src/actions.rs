use std::{
    collections::HashSet,
    fs,
    path::PathBuf,
    process::{Command, Stdio},
    time::Duration,
};

use plugin_sdk::{SharedTool, define_tool};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};
use xa11y::{App, AppExt, Element, Key};

use crate::{state::PluginState, ui_tree::UITree};

#[derive(Serialize)]
struct ActionResult {
    message: String,
}

fn done(message: String) -> Result<ActionResult, String> {
    Ok(ActionResult { message })
}

fn with_ref_element<R>(
    state: &PluginState,
    app_name: &str,
    ref_id: &str,
    f: impl FnOnce(&Element) -> Result<R, String>,
) -> Result<R, String> {
    let result = state.with_app_mut(app_name, |app| {
        app.ensure_ui_tree()?;
        let element = app
            .tree
            .references
            .get(ref_id)
            .map(|reference| reference.element().clone())
            .ok_or_else(|| {
                format!(
                    "ref {ref_id:?} not found in app {app_name:?}; call computer_use_read_ui first"
                )
            })?;
        f(&element)
    });
    match result {
        Some(result) => result,
        None => Err(format!(
            "app {app_name:?} not found; call computer_use_list_apps first"
        )),
    }
}

fn input_sim() -> Result<xa11y::InputSim, String> {
    xa11y::input_sim().map_err(|e| e.to_string())
}

struct ClickChain {
    nodes: Vec<Element>,
    point: Option<(i32, i32)>,
    original_role: String,
}

/// Collect the target ref and its ancestors, innermost first, for
/// action resolution in `execute_click`.
fn resolve_click_chain(tree: &UITree, ref_id: &str, app_name: &str) -> Result<ClickChain, String> {
    let mut seen: HashSet<String> = HashSet::new();
    let mut current_id = ref_id.to_owned();
    let mut nodes: Vec<Element> = Vec::new();
    let mut point: Option<(i32, i32)> = None;
    let mut original_role = String::new();

    loop {
        let Some(reference) = tree.references.get(current_id.as_str()) else {
            if nodes.is_empty() {
                return Err(format!(
                    "ref {ref_id:?} not found in app {app_name:?}; call computer_use_read_ui first"
                ));
            }
            break;
        };
        if !seen.insert(current_id.clone()) {
            break;
        }
        if nodes.is_empty() {
            original_role = reference.role.to_string();
        }
        let element = reference.element().clone();
        if point.is_none() {
            point = element
                .bounds
                .map(|b| (b.x + (b.width / 2) as i32, b.y + (b.height / 2) as i32));
        }
        nodes.push(element);
        let parent = reference.parent.clone();
        if parent == "#root" || !tree.references.contains_key(parent.as_str()) {
            break;
        }
        current_id = parent;
    }

    Ok(ClickChain {
        nodes,
        point,
        original_role,
    })
}

fn execute_click(chain: &ClickChain, button: &str) -> Result<String, String> {
    match button {
        "right" | "double" => {
            let sim = input_sim()?;
            let mouse = sim.mouse();
            let result = match (button, chain.point) {
                ("right", Some(point)) => mouse.right_click(point),
                ("double", Some(point)) => mouse.double_click(point),
                ("right", None) => mouse.right_click(&chain.nodes[0]),
                _ => mouse.double_click(&chain.nodes[0]),
            };
            result.map_err(|e| e.to_string())?;
            Ok(button.to_string())
        }
        "left" | "press" => execute_left_click(chain),
        other => Err(format!(
            "unknown button {other:?}; use \"left\", \"right\" or \"double\""
        )),
    }
}

fn execute_left_click(chain: &ClickChain) -> Result<String, String> {
    let mut errors: Vec<String> = Vec::new();
    for element in &chain.nodes {
        let role = element.role;
        let has = |name: &str| element.actions.iter().any(|a| a == name);

        let pressable = has("press")
            || matches!(
                role,
                xa11y::Role::Button
                    | xa11y::Role::Link
                    | xa11y::Role::MenuItem
                    | xa11y::Role::Tab
                    | xa11y::Role::TreeItem
                    | xa11y::Role::CheckBox
                    | xa11y::Role::RadioButton
                    | xa11y::Role::Switch
            );
        if pressable {
            match element.press() {
                Ok(()) => return Ok("press".to_string()),
                Err(e) => errors.push(format!("press({role}): {e}")),
            }
        }
        if has("select") || role == xa11y::Role::ListItem {
            match element.select() {
                Ok(()) => return Ok("select".to_string()),
                Err(e) => errors.push(format!("select({role}): {e}")),
            }
        }
        if has("toggle")
            || matches!(
                role,
                xa11y::Role::CheckBox | xa11y::Role::RadioButton | xa11y::Role::Switch
            )
        {
            match element.toggle() {
                Ok(()) => return Ok("toggle".to_string()),
                Err(e) => errors.push(format!("toggle({role}): {e}")),
            }
        }
        if has("expand") {
            match element.expand() {
                Ok(()) => return Ok("expand".to_string()),
                Err(e) => errors.push(format!("expand({role}): {e}")),
            }
        }
        let focusable = matches!(
            role,
            xa11y::Role::Button
                | xa11y::Role::ListItem
                | xa11y::Role::Link
                | xa11y::Role::MenuItem
                | xa11y::Role::Tab
                | xa11y::Role::TreeItem
                | xa11y::Role::TextField
                | xa11y::Role::TextArea
                | xa11y::Role::CheckBox
                | xa11y::Role::RadioButton
                | xa11y::Role::Switch
                | xa11y::Role::ComboBox
                | xa11y::Role::SpinButton
                | xa11y::Role::Slider
        );
        if focusable {
            match element.focus() {
                Ok(()) => match input_sim() {
                    Ok(sim) => match sim.keyboard().press(Key::Enter) {
                        Ok(()) => return Ok("focus+Enter".to_string()),
                        Err(e) => errors.push(format!("Enter after focus({role}): {e}")),
                    },
                    Err(e) => errors.push(format!("Enter after focus({role}): {e}")),
                },
                Err(e) => errors.push(format!("focus({role}): {e}")),
            }
        }
    }

    if let Some(point) = chain.point {
        match input_sim() {
            Ok(sim) => match sim.mouse().click(point) {
                Ok(()) => return Ok("pointer click".to_string()),
                Err(e) => errors.push(format!("pointer click: {e}")),
            },
            Err(e) => errors.push(format!("pointer click unavailable: {e}")),
        }
    }

    Err(format!(
        "no actionable element at or above the target (role {}); tried: {}",
        chain.original_role,
        errors.join("; ")
    ))
}

// Click ------------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct ClickArgs {
    /// Application name as returned by computer_use_list_apps
    app_name: String,
    /// Reference id from computer_use_read_ui output, e.g. "#ref_3"
    ref_id: String,
    /// Which click: "left" (default, semantic press), "right" or "double"
    #[serde(default)]
    button: Option<String>,
}

pub struct ClickTool;

impl ClickTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_click",
            "Click the element identified by ref_id in the named app. Resolution uses the nearest actionable element at or above the ref (press/select/toggle/expand from its advertised actions, so clicking a label inside a button activates the button), falling back to focus+Enter and then a pointer click at its bounds center. \"right\" and \"double\" synthesize a pointer click. On Wayland GTK apps whose elements expose no actions or bounds, prefer computer_use_click_text with the visible name instead. Call computer_use_list_apps then computer_use_read_ui first to get ref_ids.",
            move |args: ClickArgs| -> Result<ActionResult, String> {
                let button = args.button.as_deref().unwrap_or("left");
                let chain = state.with_app_mut(&args.app_name, |app| {
                    app.ensure_ui_tree()?;
                    resolve_click_chain(&app.tree, &args.ref_id, &args.app_name)
                });
                let chain = match chain {
                    Some(result) => result?,
                    None => {
                        return Err(format!(
                            "app {:?} not found; call computer_use_list_apps first",
                            args.app_name
                        ));
                    }
                };
                let via = execute_click(&chain, button)?;
                done(format!(
                    "clicked {button} on {} in {:?} via {via}",
                    args.ref_id, args.app_name
                ))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

// Find / click by name ---------------------------------------------------

#[derive(Serialize)]
struct FindMatch {
    ref_id: String,
    role: String,
    name: String,
    actions: Vec<String>,
    path: String,
    #[serde(skip)]
    exact: bool,
    #[serde(skip)]
    actionable: bool,
}

#[derive(Serialize)]
struct FindElementResult {
    matches: Vec<FindMatch>,
}

fn ref_path(tree: &UITree, ref_id: &str) -> String {
    let mut parts: Vec<String> = Vec::new();
    let mut seen: HashSet<String> = HashSet::new();
    let mut current = ref_id.to_owned();
    loop {
        if !seen.insert(current.clone()) {
            break;
        }
        let Some(reference) = tree.references.get(current.as_str()) else {
            break;
        };
        if !reference.name.is_empty() {
            parts.push(reference.name.clone());
        }
        if reference.parent == "#root" || !tree.references.contains_key(reference.parent.as_str()) {
            break;
        }
        current = reference.parent.clone();
    }
    parts.reverse();
    parts.join(" / ")
}

fn find_matches(tree: &UITree, query: &str) -> Vec<FindMatch> {
    let wanted = query.to_lowercase();
    let mut exact = Vec::new();
    let mut partial = Vec::new();
    for reference in tree.references.values() {
        let name_lower = reference.name.to_lowercase();
        let is_exact = name_lower == wanted;
        if !is_exact && !name_lower.contains(&wanted) {
            continue;
        }
        let role = reference.role.to_string();
        let actions = reference.element().actions.clone();
        let actionable = matches!(
            role.as_str(),
            "Button"
                | "Link"
                | "MenuItem"
                | "Tab"
                | "TreeItem"
                | "CheckBox"
                | "RadioButton"
                | "Switch"
                | "ListItem"
                | "ComboBox"
                | "TextField"
                | "TextArea"
        ) || actions
            .iter()
            .any(|a| matches!(a.as_str(), "press" | "select" | "toggle" | "expand"));
        let m = FindMatch {
            ref_id: reference.id.clone(),
            role,
            name: reference.name.clone(),
            actions,
            path: ref_path(tree, &reference.id),
            exact: is_exact,
            actionable,
        };
        if is_exact {
            exact.push(m);
        } else {
            partial.push(m);
        }
    }
    exact.extend(partial);
    exact
}

#[derive(Deserialize, JsonSchema)]
struct FindElementArgs {
    /// Application name as returned by computer_use_list_apps
    app_name: String,
    /// Visible name to search for, case-insensitive, e.g. "Bluetooth"
    query: String,
}

pub struct FindElementTool;

impl FindElementTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_find_element",
            "Search the scanned UI tree of an app by visible name (case-insensitive substring, exact matches first). Returns each match's ref_id, role, advertised actions and ancestor path, so you can pick the actionable ref instead of guessing from the full tree. Call computer_use_list_apps first.",
            move |args: FindElementArgs| -> Result<FindElementResult, String> {
                let result = state.with_app_mut(&args.app_name, |app| {
                    app.ensure_ui_tree()?;
                    Ok::<Vec<FindMatch>, String>(find_matches(&app.tree, &args.query))
                });
                match result {
                    Some(Ok(matches)) => Ok(FindElementResult { matches }),
                    Some(Err(err)) => Err(err),
                    None => Err(format!(
                        "app {:?} not found; call computer_use_list_apps first",
                        args.app_name
                    )),
                }
            },
            vec!["computer_use".to_owned()],
        )
    }
}

#[derive(Deserialize, JsonSchema)]
struct ClickByNameArgs {
    /// Application name as returned by computer_use_list_apps
    app_name: String,
    /// Visible name of the element to click, e.g. "Bluetooth"
    name: String,
    /// Which click: "left" (default), "right" or "double"
    #[serde(default)]
    button: Option<String>,
}

pub struct ClickByNameTool;

impl ClickByNameTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_click_by_name",
            "Click the actionable element whose visible name matches `name` in the named app, without needing a ref_id. Exact name matches win; if several actionable elements match equally, it fails listing the candidates so you can disambiguate with computer_use_click. Call computer_use_list_apps first.",
            move |args: ClickByNameArgs| -> Result<ActionResult, String> {
                let button = args.button.as_deref().unwrap_or("left");
                let chain = state.with_app_mut(&args.app_name, |app| {
                    app.ensure_ui_tree()?;
                    let matches = find_matches(&app.tree, &args.name);
                    let describe = |m: &FindMatch| {
                        format!("{} {} {:?} ({})", m.ref_id, m.role, m.name, m.path)
                    };
                    let pool: Vec<&FindMatch> = matches
                        .iter()
                        .filter(|m| m.exact && m.actionable)
                        .collect();
                    let pool: Vec<&FindMatch> = if pool.is_empty() {
                        matches.iter().filter(|m| m.actionable).collect()
                    } else {
                        pool
                    };
                    match pool.as_slice() {
                        [only] => resolve_click_chain(&app.tree, &only.ref_id, &args.app_name),
                        [] => Err(format!(
                            "no actionable element named {:?} in {:?}; matches: {}; call computer_use_read_ui or computer_use_find_element",
                            args.name,
                            args.app_name,
                            matches
                                .iter()
                                .map(describe)
                                .collect::<Vec<_>>()
                                .join("; ")
                        )),
                        many => Err(format!(
                            "multiple actionable elements named {:?} in {:?}: {}; call with an exact ref_id via computer_use_click",
                            args.name,
                            args.app_name,
                            many.iter()
                                .map(|m| describe(m))
                                .collect::<Vec<_>>()
                                .join("; ")
                        )),
                    }
                });
                let chain = match chain {
                    Some(result) => result?,
                    None => {
                        return Err(format!(
                            "app {:?} not found; call computer_use_list_apps first",
                            args.app_name
                        ));
                    }
                };
                let via = execute_click(&chain, button)?;
                done(format!(
                    "clicked {button} {:?} in {:?} via {via}",
                    args.name, args.app_name
                ))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

// Type text --------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct TypeTextArgs {
    /// Application name as returned by computer_use_list_apps
    app_name: String,
    /// Reference id of the text field from computer_use_read_ui output
    ref_id: String,
    /// Text to enter
    text: String,
    /// "type" (default) inserts at the caret after focusing the field;
    /// "set" replaces the field's whole value
    #[serde(default)]
    mode: Option<String>,
}

pub struct TypeTextTool;

impl TypeTextTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_type_text",
            "Enter text into the field identified by ref_id in the named app. Mode \"type\" (default) focuses the field and inserts text at the caret; mode \"set\" replaces the whole value. Call computer_use_list_apps then computer_use_read_ui first.",
            move |args: TypeTextArgs| -> Result<ActionResult, String> {
                let mode = args.mode.as_deref().unwrap_or("type");
                with_ref_element(&state, &args.app_name, &args.ref_id, |element| match mode {
                    "type" => {
                        element.focus().map_err(|e| e.to_string())?;
                        element.type_text(&args.text).map_err(|e| e.to_string())
                    }
                    "set" => element.set_value(&args.text).map_err(|e| e.to_string()),
                    other => Err(format!("unknown mode {other:?}; use \"type\" or \"set\"")),
                })?;
                done(format!(
                    "entered text into {} in {:?} (mode {mode})",
                    args.ref_id, args.app_name
                ))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

fn activate_app_window(state: &PluginState, app_name: &str) -> Result<(), String> {
    let result = state.with_app_mut(app_name, |app| {
        app.ensure_ui_tree()?;
        let window = app
            .tree
            .references
            .values()
            .find(|reference| reference.is_window())
            .map(|reference| reference.element().clone())
            .ok_or_else(|| {
                format!("no window found for app {app_name:?}; call computer_use_read_ui first")
            })?;
        match window.activate() {
            Ok(()) => Ok(()),
            Err(err) => {
                // GTK4 frames often decline GrabFocus for activate; try a
                // plain focus, then clicking the title bar area, which
                // raises the window on Wayland just as well.
                if window.focus().is_ok() {
                    return Ok(());
                }
                let Some(bounds) = window.bounds else {
                    return Err(err.to_string());
                };
                let point = (bounds.x + (bounds.width / 2) as i32, bounds.y + 10);
                let sim = input_sim()?;
                sim.mouse()
                    .click(point)
                    .map_err(|e| format!("activate failed: {err}; raise-by-click failed: {e}"))
            }
        }
    });
    match result {
        Some(result) => result,
        None => Err(format!(
            "app {app_name:?} not found; call computer_use_list_apps first"
        )),
    }
}

// Focus ------------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct FocusArgs {
    /// Application name as returned by computer_use_list_apps
    app_name: String,
    /// Optional reference id to focus; omit to bring the app window to the foreground
    #[serde(default)]
    ref_id: Option<String>,
}

pub struct FocusTool;

impl FocusTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_focus",
            "Focus an element by ref_id, or bring the named app's window to the foreground when ref_id is omitted. Call computer_use_list_apps first (and computer_use_read_ui for ref_ids).",
            move |args: FocusArgs| -> Result<ActionResult, String> {
                if let Some(ref_id) = &args.ref_id {
                    with_ref_element(&state, &args.app_name, ref_id, |element| {
                        element.focus().map_err(|e| e.to_string())
                    })?;
                    return done(format!("focused {} in {:?}", ref_id, args.app_name));
                }

                activate_app_window(&state, &args.app_name)?;
                done(format!(
                    "brought window of {:?} to foreground",
                    args.app_name
                ))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

// Open app ---------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct OpenAppArgs {
    /// App to open, by running-app name, desktop id (e.g. "org.gnome.Calculator"), desktop Name, or executable name
    app_name: String,
}

pub struct OpenAppTool;

impl OpenAppTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_open_app",
            "Open an app by name and bring its window to the foreground. If the app is already running it is just focused; otherwise it is launched via its .desktop entry (gtk-launch) or as a plain executable, then focused once it appears.",
            move |args: OpenAppArgs| -> Result<ActionResult, String> {
                open_app(&state, &args.app_name)
            },
            vec!["computer_use".to_owned()],
        )
    }
}

fn app_name_matches(candidate: &str, wanted: &str) -> bool {
    // Running-app names often differ from the display name the user (or
    // model) passes: Settings runs as "gnome-control-center".
    let wanted = wanted.to_lowercase();
    let candidate = candidate.to_lowercase();
    candidate == wanted
        || candidate.strip_prefix("gnome-") == Some(wanted.as_str())
        || (wanted == "settings" && candidate == "gnome-control-center")
}

fn open_app(state: &PluginState, app_name: &str) -> Result<ActionResult, String> {
    let wanted = app_name.to_owned();
    let matches = |data: &xa11y::ElementData| {
        data.name
            .as_deref()
            .is_some_and(|name| app_name_matches(name, &wanted))
    };

    if let Ok(app) = App::find(Duration::ZERO, matches) {
        let name = app.name.clone();
        state.set_app(
            name.clone(),
            crate::ui_tree::AppUIData::new(app, crate::ui_tree::UITree::new()),
        );
        return Ok(match activate_app_window(state, &name) {
            Ok(()) => ActionResult {
                message: format!("focused already-running app {name:?}"),
            },
            Err(err) => ActionResult {
                message: format!(
                    "already-running app {name:?} is open (could not focus its window: {err})"
                ),
            },
        });
    }

    let method = launch_external(app_name)?;
    match App::find(Duration::from_secs(5), matches) {
        Ok(app) => {
            let name = app.name.clone();
            state.set_app(
                name.clone(),
                crate::ui_tree::AppUIData::new(app, crate::ui_tree::UITree::new()),
            );
            Ok(match activate_app_window(state, &name) {
                Ok(()) => ActionResult {
                    message: format!("opened and focused {name:?} via {method}"),
                },
                Err(err) => ActionResult {
                    message: format!(
                        "opened {name:?} via {method} (could not focus its window: {err})"
                    ),
                },
            })
        }
        Err(_) => done(format!(
            "launched {app_name:?} via {method}; it has not appeared in the accessibility tree yet"
        )),
    }
}

struct DesktopEntry {
    id: String,
    exec: Option<String>,
}

fn application_dirs() -> Vec<PathBuf> {
    let mut dirs = vec![
        PathBuf::from("/usr/share/applications"),
        PathBuf::from("/usr/local/share/applications"),
        PathBuf::from("/var/lib/flatpak/exports/share/applications"),
    ];
    if let Ok(home) = std::env::var("HOME") {
        let home = PathBuf::from(home);
        dirs.push(home.join(".local/share/applications"));
        dirs.push(home.join(".local/share/flatpak/exports/share/applications"));
    }
    dirs
}

fn find_desktop_entry(app_name: &str, dirs: &[PathBuf]) -> Option<DesktopEntry> {
    let wanted = app_name.to_lowercase();
    for dir in dirs {
        let Ok(entries) = fs::read_dir(dir) else {
            continue;
        };
        for entry in entries.flatten() {
            let path = entry.path();
            if path.extension().is_none_or(|ext| ext != "desktop") {
                continue;
            }
            let id = path.file_stem()?.to_string_lossy().into_owned();
            let Ok(content) = fs::read_to_string(&path) else {
                continue;
            };
            let mut name = None;
            let mut exec = None;
            for line in content.lines() {
                if let Some(value) = line.strip_prefix("Name=") {
                    name = Some(value.trim().to_string());
                } else if let Some(value) = line.strip_prefix("Exec=") {
                    exec = Some(value.trim().to_string());
                }
            }
            if id.eq_ignore_ascii_case(app_name)
                || id.eq_ignore_ascii_case(&wanted)
                || name.is_some_and(|n| n.eq_ignore_ascii_case(app_name))
            {
                return Some(DesktopEntry { id, exec });
            }
        }
    }
    None
}

fn spawn_detached(program: &str, args: &[&str]) -> Result<(), String> {
    let mut child = Command::new(program)
        .args(args)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|e| format!("failed to launch {program:?}: {e}"))?;
    std::thread::spawn(move || {
        let _ = child.wait();
    });
    Ok(())
}

fn launch_external(app_name: &str) -> Result<String, String> {
    if let Some(entry) = find_desktop_entry(app_name, &application_dirs()) {
        if spawn_detached("gtk-launch", &[&entry.id]).is_ok() {
            return Ok(format!("gtk-launch {}", entry.id));
        }
        if let Some(exec) = &entry.exec {
            let tokens: Vec<&str> = exec
                .split_whitespace()
                .filter(|token| !(token.starts_with('%') && token.len() <= 2))
                .collect();
            if let Some((program, args)) = tokens.split_first() {
                spawn_detached(program, args)?;
                return Ok(format!("desktop Exec {program}"));
            }
        }
        return Err(format!(
            "found desktop entry {} but could not launch it",
            entry.id
        ));
    }

    if !app_name.contains(char::is_whitespace) {
        spawn_detached(app_name, &[])?;
        return Ok(format!("executable {app_name}"));
    }

    Err(format!(
        "app {app_name:?} is not running and no .desktop entry or executable matches it"
    ))
}

// Mouse move -------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct MouseMoveArgs {
    /// Absolute screen x coordinate (provide together with y)
    #[serde(default)]
    x: Option<i32>,
    /// Absolute screen y coordinate (provide together with x)
    #[serde(default)]
    y: Option<i32>,
    /// Application name when hovering an element instead of raw coordinates
    #[serde(default)]
    app_name: Option<String>,
    /// Element reference to hover when app_name is given
    #[serde(default)]
    ref_id: Option<String>,
}

pub struct MouseMoveTool;

impl MouseMoveTool {
    pub fn create(state: PluginState) -> SharedTool {
        define_tool(
            "computer_use_move_mouse",
            "Move the mouse pointer to absolute screen coordinates (x and y), or hover the center of an element when app_name and ref_id are given.",
            move |args: MouseMoveArgs| -> Result<ActionResult, String> {
                if let (Some(app_name), Some(ref_id)) = (&args.app_name, &args.ref_id) {
                    with_ref_element(&state, app_name, ref_id, |element| {
                        input_sim()?
                            .mouse()
                            .move_to(element)
                            .map_err(|e| e.to_string())
                    })?;
                    return done(format!("moved mouse over {ref_id} in {app_name:?}"));
                }
                match (args.x, args.y) {
                    (Some(x), Some(y)) => {
                        input_sim()?
                            .mouse()
                            .move_to((x, y))
                            .map_err(|e| e.to_string())?;
                        done(format!("moved mouse to ({x}, {y})"))
                    }
                    _ => {
                        Err("provide either x and y coordinates, or app_name and ref_id"
                            .to_string())
                    }
                }
            },
            vec!["computer_use".to_owned()],
        )
    }
}

// Send keys --------------------------------------------------------------

#[derive(Deserialize, JsonSchema)]
struct PressKeyArgs {
    /// Key or chord to send, e.g. "Enter", "Escape", "F5", "ctrl+s", "alt+Tab"
    key: String,
}

pub struct PressKeyTool;

impl PressKeyTool {
    pub fn create() -> SharedTool {
        define_tool(
            "computer_use_press_key",
            "Send a key press to the currently focused element, e.g. \"Enter\", \"Escape\", \"F5\", or a chord like \"ctrl+s\" / \"alt+Tab\". For entering longer text into a field, prefer computer_use_type_text.",
            |args: PressKeyArgs| -> Result<ActionResult, String> {
                let (key, held) = parse_key_spec(&args.key)?;
                let sim = input_sim()?;
                let keyboard = sim.keyboard();
                if held.is_empty() {
                    keyboard.press(key).map_err(|e| e.to_string())?;
                } else {
                    keyboard.chord(key, &held).map_err(|e| e.to_string())?;
                }
                done(format!("sent key {}", args.key))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

// Screenshot OCR (coordinate-based) ---------------------------------------
//
// On Wayland + GTK4, AT-SPI exposes neither actions nor bounds for many
// widgets, so ref-based clicking has nothing to act on. Coordinates from
// a screenshot are the remaining channel: capture the screen, OCR it
// locally with tesseract, and click the center of the matched word.

#[derive(Serialize)]
struct OcrWord {
    text: String,
    x: i32,
    y: i32,
    width: i32,
    height: i32,
    conf: f32,
}

#[derive(Serialize)]
struct OcrScreen {
    width: u32,
    height: u32,
    scale: f32,
    words: Vec<OcrWord>,
}

fn ocr_screen() -> Result<OcrScreen, String> {
    let shot = xa11y::screenshot().map_err(|e| format!("screenshot failed: {e}"))?;
    let png = shot
        .to_png()
        .map_err(|e| format!("screenshot encode failed: {e}"))?;
    let path = std::env::temp_dir().join(format!("nagare-ocr-{}.png", std::process::id()));
    fs::write(&path, &png).map_err(|e| format!("writing screenshot failed: {e}"))?;

    let output = Command::new("tesseract")
        .arg(&path)
        .args(["stdout", "--psm", "11", "tsv"])
        .output();
    let output = match output {
        Ok(output) => output,
        Err(e) => {
            let _ = fs::remove_file(&path);
            return Err(format!(
                "tesseract OCR is not available (install it, e.g. sudo pacman -S tesseract): {e}"
            ));
        }
    };
    if !output.status.success() {
        let _ = fs::remove_file(&path);
        return Err(format!(
            "tesseract failed: {}",
            String::from_utf8_lossy(&output.stderr).trim()
        ));
    }
    let _ = fs::remove_file(&path);

    let scale = if shot.scale > 0.0 { shot.scale } else { 1.0 };
    let to_logical = |px: i32| (px as f32 / scale).round() as i32;
    let stdout = String::from_utf8_lossy(&output.stdout);
    let mut words = Vec::new();
    for line in stdout.lines().skip(1) {
        let cols: Vec<&str> = line.split('\t').collect();
        if cols.len() < 12 || cols[0] != "5" {
            continue;
        }
        let text = cols[11].trim();
        if text.is_empty() {
            continue;
        }
        let parse = |i: usize| cols[i].parse::<i32>().unwrap_or(0);
        words.push(OcrWord {
            text: text.to_string(),
            x: to_logical(parse(6)),
            y: to_logical(parse(7)),
            width: to_logical(parse(8)),
            height: to_logical(parse(9)),
            conf: cols[10].parse::<f32>().unwrap_or(-1.0),
        });
    }
    Ok(OcrScreen {
        width: shot.width,
        height: shot.height,
        scale,
        words,
    })
}

fn click_point(point: (i32, i32), button: &str) -> Result<(), String> {
    let sim = input_sim()?;
    let mouse = sim.mouse();
    let result = match button {
        "left" | "press" => mouse.click(point),
        "right" => mouse.right_click(point),
        "double" => mouse.double_click(point),
        other => {
            return Err(format!(
                "unknown button {other:?}; use \"left\", \"right\" or \"double\""
            ));
        }
    };
    result.map_err(|e| e.to_string())
}

#[derive(Deserialize, JsonSchema)]
struct OcrScreenArgs {}

pub struct OcrScreenTool;

impl OcrScreenTool {
    pub fn create() -> SharedTool {
        define_tool(
            "computer_use_ocr_screen",
            "Capture the screen and OCR it locally, returning every recognized word with its logical screen coordinates (x, y, width, height), confidence, and the screen size/scale. Use this when AT-SPI refs have no actions or bounds (common on Wayland GTK apps), then click a word's center with computer_use_click_at. The first capture may ask for screen-capture permission in a portal dialog.",
            |_args: OcrScreenArgs| -> Result<OcrScreen, String> { ocr_screen() },
            vec!["computer_use".to_owned()],
        )
    }
}

#[derive(Deserialize, JsonSchema)]
struct ClickAtArgs {
    /// Logical screen x coordinate
    x: i32,
    /// Logical screen y coordinate
    y: i32,
    /// Which click: "left" (default), "right" or "double"
    #[serde(default)]
    button: Option<String>,
}

pub struct ClickAtTool;

impl ClickAtTool {
    pub fn create() -> SharedTool {
        define_tool(
            "computer_use_click_at",
            "Click at absolute logical screen coordinates (x, y), e.g. the center of a word returned by computer_use_ocr_screen.",
            |args: ClickAtArgs| -> Result<ActionResult, String> {
                let button = args.button.as_deref().unwrap_or("left");
                click_point((args.x, args.y), button)?;
                done(format!("clicked {button} at ({}, {})", args.x, args.y))
            },
            vec!["computer_use".to_owned()],
        )
    }
}

#[derive(Deserialize, JsonSchema)]
struct ClickTextArgs {
    /// Visible word or phrase to click, e.g. "Bluetooth"
    query: String,
    /// Which click: "left" (default), "right" or "double"
    #[serde(default)]
    button: Option<String>,
}

pub struct ClickTextTool;

impl ClickTextTool {
    pub fn create() -> SharedTool {
        define_tool(
            "computer_use_click_text",
            "Screenshot the screen, OCR it, and click the center of the word matching `query` (exact match first, then substring). Fails listing candidates when several words match equally, so you can disambiguate with computer_use_click_at. Prefer this over ref-based clicking on Wayland GTK apps.",
            |args: ClickTextArgs| -> Result<ActionResult, String> {
                let button = args.button.as_deref().unwrap_or("left");
                if !matches!(button, "left" | "press" | "right" | "double") {
                    return Err(format!(
                        "unknown button {button:?}; use \"left\", \"right\" or \"double\""
                    ));
                }
                let screen = ocr_screen()?;
                let wanted = args.query.to_lowercase();
                let mut matches: Vec<&OcrWord> = screen
                    .words
                    .iter()
                    .filter(|w| w.text.eq_ignore_ascii_case(&wanted))
                    .collect();
                if matches.is_empty() {
                    matches = screen
                        .words
                        .iter()
                        .filter(|w| w.text.to_lowercase().contains(&wanted))
                        .collect();
                }
                match matches.as_slice() {
                    [] => Err(format!(
                        "text {:?} not found on screen ({} words OCRed); call computer_use_ocr_screen to see what is visible",
                        args.query,
                        screen.words.len()
                    )),
                    [word] => {
                        let point = (word.x + word.width / 2, word.y + word.height / 2);
                        click_point(point, button)?;
                        done(format!(
                            "clicked {button} on {:?} at ({}, {})",
                            word.text, point.0, point.1
                        ))
                    }
                    many => Err(format!(
                        "multiple words match {:?}: {}; call computer_use_click_at with a center point",
                        args.query,
                        many.iter()
                            .map(|w| format!(
                                "{:?} at ({}, {})",
                                w.text,
                                w.x + w.width / 2,
                                w.y + w.height / 2
                            ))
                            .collect::<Vec<_>>()
                            .join("; ")
                    )),
                }
            },
            vec!["computer_use".to_owned()],
        )
    }
}

fn parse_key_spec(spec: &str) -> Result<(Key, Vec<Key>), String> {
    let tokens: Vec<&str> = spec
        .split('+')
        .map(str::trim)
        .filter(|token| !token.is_empty())
        .collect();
    let Some((last, modifiers)) = tokens.split_last() else {
        return Err("empty key specification".to_string());
    };

    let mut held = Vec::new();
    for token in modifiers {
        let modifier = parse_key_token(token)?;
        match modifier {
            Key::Shift | Key::Ctrl | Key::Alt | Key::Meta => held.push(modifier),
            _other => {
                return Err(format!(
                    "{token:?} is not a modifier; only ctrl, alt, shift and meta/super can prefix a chord"
                ));
            }
        }
    }

    let (key, needs_shift) = parse_key_token_with_shift(last)?;
    if needs_shift && !held.contains(&Key::Shift) {
        held.push(Key::Shift);
    }
    Ok((key, held))
}

fn parse_key_token(token: &str) -> Result<Key, String> {
    Ok(parse_key_token_with_shift(token)?.0)
}

fn parse_key_token_with_shift(token: &str) -> Result<(Key, bool), String> {
    let lower = token.to_lowercase();
    match lower.as_str() {
        "enter" | "return" => Ok((Key::Enter, false)),
        "escape" | "esc" => Ok((Key::Escape, false)),
        "backspace" => Ok((Key::Backspace, false)),
        "tab" => Ok((Key::Tab, false)),
        "space" => Ok((Key::Space, false)),
        "delete" | "del" => Ok((Key::Delete, false)),
        "insert" => Ok((Key::Insert, false)),
        "arrowup" | "up" => Ok((Key::ArrowUp, false)),
        "arrowdown" | "down" => Ok((Key::ArrowDown, false)),
        "arrowleft" | "left" => Ok((Key::ArrowLeft, false)),
        "arrowright" | "right" => Ok((Key::ArrowRight, false)),
        "home" => Ok((Key::Home, false)),
        "end" => Ok((Key::End, false)),
        "pageup" => Ok((Key::PageUp, false)),
        "pagedown" => Ok((Key::PageDown, false)),
        "ctrl" | "control" => Ok((Key::Ctrl, false)),
        "alt" => Ok((Key::Alt, false)),
        "shift" => Ok((Key::Shift, false)),
        "meta" | "super" | "cmd" | "win" => Ok((Key::Meta, false)),
        _ => {
            if let Some(n) = lower
                .strip_prefix('f')
                .and_then(|rest| rest.parse::<u8>().ok())
                .filter(|n| (1..=12).contains(n))
            {
                return Ok((Key::F(n), false));
            }
            let mut chars = token.chars();
            match (chars.next(), chars.next()) {
                (Some(c), None) => {
                    let needs_shift = c.is_ascii_uppercase();
                    Ok((Key::Char(c.to_ascii_lowercase()), needs_shift))
                }
                _ => Err(format!(
                    "unknown key {token:?}; use a single character, F1-F12, Enter, Escape, Tab, arrows, or a chord like ctrl+s"
                )),
            }
        }
    }
}
