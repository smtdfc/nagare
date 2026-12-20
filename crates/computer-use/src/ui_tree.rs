use std::{
    collections::{HashMap, HashSet},
    fmt,
};

use indexmap::IndexMap;
use xa11y::{App, Element};

const ALLOW_ROLES: &[xa11y::Role] = &[
    xa11y::Role::Window,
    xa11y::Role::Dialog,
    xa11y::Role::Alert,
    xa11y::Role::Status,
    xa11y::Role::Toolbar,
    xa11y::Role::MenuBar,
    xa11y::Role::Menu,
    xa11y::Role::TabGroup,
    xa11y::Role::List,
    xa11y::Role::Table,
    xa11y::Role::Button,
    xa11y::Role::CheckBox,
    xa11y::Role::RadioButton,
    xa11y::Role::Switch,
    xa11y::Role::TextField,
    xa11y::Role::TextArea,
    xa11y::Role::ComboBox,
    xa11y::Role::Slider,
    xa11y::Role::SpinButton,
    xa11y::Role::Link,
    xa11y::Role::Tab,
    xa11y::Role::MenuItem,
    xa11y::Role::ListItem,
    xa11y::Role::TreeItem,
    xa11y::Role::Heading,
    xa11y::Role::StaticText,
];

#[derive(Debug)]
pub enum UITreeNodeRole {
    Window,
    Button,
    CheckBox,
    RadioButton,
    TextField,
    TextArea,
    StaticText,
    ComboBox,
    List,
    ListItem,
    Menu,
    MenuItem,
    MenuBar,
    Tab,
    TabGroup,
    Table,
    TableRow,
    TableCell,
    Toolbar,
    ScrollBar,
    Slider,
    Image,
    Link,
    Group,
    Dialog,
    Alert,
    ProgressBar,
    TreeItem,
    WebArea,
    Heading,
    Separator,
    SplitGroup,
    Switch,
    SpinButton,
    Tooltip,
    Status,
    Landmark,
    ScrollThumb,
}

impl fmt::Display for UITreeNodeRole {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:?}", self)
    }
}

pub struct UITreeRef {
    pub id: String,
    pub name: String,
    pub role: UITreeNodeRole,
    pub parent: String,
    element: Element,
}

impl UITreeRef {
    pub fn element(&self) -> &Element {
        &self.element
    }

    pub fn is_window(&self) -> bool {
        matches!(self.role, UITreeNodeRole::Window | UITreeNodeRole::Dialog)
    }
}

impl fmt::Display for UITreeRef {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "[Ref: {} | Role: {} | Name: {}] -> [{}]",
            self.id, self.role, self.name, self.parent
        )
    }
}

pub struct UITree {
    pub references: IndexMap<String, UITreeRef>,
    pub counter: usize,
}

impl UITree {
    pub fn new() -> Self {
        Self {
            references: IndexMap::new(),
            counter: 0,
        }
    }

    fn map_role(&self, role: xa11y::Role) -> UITreeNodeRole {
        match role {
            xa11y::Role::Window => UITreeNodeRole::Window,
            xa11y::Role::Button => UITreeNodeRole::Button,
            xa11y::Role::CheckBox => UITreeNodeRole::CheckBox,
            xa11y::Role::RadioButton => UITreeNodeRole::RadioButton,
            xa11y::Role::TextField => UITreeNodeRole::TextField,
            xa11y::Role::TextArea => UITreeNodeRole::TextArea,
            xa11y::Role::StaticText => UITreeNodeRole::StaticText,
            xa11y::Role::ComboBox => UITreeNodeRole::ComboBox,
            xa11y::Role::List => UITreeNodeRole::List,
            xa11y::Role::ListItem => UITreeNodeRole::ListItem,
            xa11y::Role::Menu => UITreeNodeRole::Menu,
            xa11y::Role::MenuItem => UITreeNodeRole::MenuItem,
            xa11y::Role::MenuBar => UITreeNodeRole::MenuBar,
            xa11y::Role::Tab => UITreeNodeRole::Tab,
            xa11y::Role::TabGroup => UITreeNodeRole::TabGroup,
            xa11y::Role::Table => UITreeNodeRole::Table,
            xa11y::Role::TableRow => UITreeNodeRole::TableRow,
            xa11y::Role::TableCell => UITreeNodeRole::TableCell,
            xa11y::Role::Toolbar => UITreeNodeRole::Toolbar,
            xa11y::Role::ScrollBar => UITreeNodeRole::ScrollBar,
            xa11y::Role::Slider => UITreeNodeRole::Slider,
            xa11y::Role::Image => UITreeNodeRole::Image,
            xa11y::Role::Link => UITreeNodeRole::Link,
            xa11y::Role::Group => UITreeNodeRole::Group,
            xa11y::Role::Dialog => UITreeNodeRole::Dialog,
            xa11y::Role::Alert => UITreeNodeRole::Alert,
            xa11y::Role::ProgressBar => UITreeNodeRole::ProgressBar,
            xa11y::Role::TreeItem => UITreeNodeRole::TreeItem,
            xa11y::Role::WebArea => UITreeNodeRole::WebArea,
            xa11y::Role::Heading => UITreeNodeRole::Heading,
            xa11y::Role::Separator => UITreeNodeRole::Separator,
            xa11y::Role::SplitGroup => UITreeNodeRole::SplitGroup,
            xa11y::Role::Switch => UITreeNodeRole::Switch,
            xa11y::Role::SpinButton => UITreeNodeRole::SpinButton,
            xa11y::Role::Tooltip => UITreeNodeRole::Tooltip,
            xa11y::Role::Status => UITreeNodeRole::Status,
            xa11y::Role::Landmark => UITreeNodeRole::Landmark,
            xa11y::Role::ScrollThumb => UITreeNodeRole::ScrollThumb,
            _ => UITreeNodeRole::Button,
        }
    }

    pub fn scan(&mut self, node: &Element, parent: &str) {
        let mut current_parent = parent.to_owned();

        if ALLOW_ROLES.contains(&node.role) {
            let ref_id = format!("#ref_{}", self.counter);
            let ref_name = node.name.as_deref().unwrap_or("no_name");
            let reference = UITreeRef {
                id: ref_id.clone(),
                name: ref_name.to_owned(),
                role: self.map_role(node.role),
                parent: parent.to_owned(),
                element: node.clone(),
            };

            self.references.insert(ref_id.clone(), reference);
            self.counter += 1;
            current_parent = ref_id;
        }

        let children = match node.children() {
            Ok(children) => children,
            Err(_) => vec![],
        };
        if children.len() > 0 {
            for element in children {
                self.scan(&element, &current_parent);
            }
        }
    }

    /// Render the tree as indented text for the agent to read, e.g.
    ///
    /// ```text
    /// - #ref_0 [Window] "Settings"
    ///   - #ref_1 [Button] "OK"
    /// ```
    fn children_map(&self) -> HashMap<String, Vec<String>> {
        let mut children: HashMap<String, Vec<String>> = HashMap::new();
        for reference in self.references.values() {
            children
                .entry(reference.parent.clone())
                .or_default()
                .push(reference.id.clone());
        }
        children
    }

    /// Nested JSON roots for the agent: each node carries its ref id,
    /// role, name, advertised accessibility actions and children.
    pub fn roots_json(&self) -> Vec<serde_json::Value> {
        let children = self.children_map();
        let mut visited: HashSet<String> = HashSet::new();
        let mut roots = Vec::new();
        for reference in self.references.values() {
            if reference.parent != reference.id && !self.references.contains_key(&reference.parent)
            {
                roots.push(self.node_json(reference, &children, &mut visited));
            }
        }
        for reference in self.references.values() {
            if !visited.contains(&reference.id) {
                roots.push(self.node_json(reference, &children, &mut visited));
            }
        }
        roots
    }

    fn node_json(
        &self,
        reference: &UITreeRef,
        children: &HashMap<String, Vec<String>>,
        visited: &mut HashSet<String>,
    ) -> serde_json::Value {
        visited.insert(reference.id.clone());
        let mut child_nodes = Vec::new();
        if let Some(kids) = children.get(&reference.id) {
            for kid_id in kids.clone() {
                if visited.contains(&kid_id) {
                    continue;
                }
                if let Some(kid) = self.references.get(kid_id.as_str()) {
                    child_nodes.push(self.node_json(kid, children, visited));
                }
            }
        }
        serde_json::json!({
            "id": reference.id,
            "role": reference.role.to_string(),
            "name": reference.name,
            "actions": reference.element().actions,
            "focused": reference.element().states.focused,
            "children": child_nodes,
        })
    }

    pub fn render(&self) -> String {
        let children = self.children_map();

        let mut out = String::new();
        let mut visited: HashSet<String> = HashSet::new();
        for reference in self.references.values() {
            if reference.parent != reference.id && !self.references.contains_key(&reference.parent)
            {
                self.render_node(reference, 0, &children, &mut visited, &mut out);
            }
        }
        // Anything left has a missing or cyclic parent; list it flat so
        // no scanned element is silently dropped.
        for reference in self.references.values() {
            if !visited.contains(&reference.id) {
                self.render_node(reference, 0, &children, &mut visited, &mut out);
            }
        }
        out
    }

    fn render_node(
        &self,
        reference: &UITreeRef,
        depth: usize,
        children: &HashMap<String, Vec<String>>,
        visited: &mut HashSet<String>,
        out: &mut String,
    ) {
        if !visited.insert(reference.id.clone()) {
            return;
        }
        if !out.is_empty() {
            out.push('\n');
        }
        for _ in 0..depth {
            out.push_str("  ");
        }
        out.push_str(&format!(
            "- {} [{}] \"{}\"",
            reference.id,
            reference.role,
            escape_name(&reference.name)
        ));
        if let Some(kids) = children.get(reference.id.as_str()) {
            for kid in kids {
                if let Some(child) = self.references.get(kid.as_str()) {
                    self.render_node(child, depth + 1, children, visited, out);
                }
            }
        }
    }

    pub fn display(&self) {
        println!("{}", self.render());
    }
}

fn escape_name(name: &str) -> String {
    name.replace('\\', "\\\\")
        .replace('"', "\\\"")
        .replace('\n', "\\n")
        .replace('\r', "\\r")
        .replace('\t', "\\t")
}

pub struct AppUIData {
    app: App,
    pub tree: UITree,
    pub is_scan: bool,
}

impl AppUIData {
    pub fn new(app: App, tree: UITree) -> Self {
        Self {
            app,
            tree,
            is_scan: false,
        }
    }

    pub fn ensure_ui_tree(&mut self) -> Result<(), String> {
        if !self.is_scan {
            self.scan_ui_tree()
        } else {
            Ok(())
        }
    }

    pub fn scan_ui_tree(&mut self) -> Result<(), String> {
        let children = self.app.children().map_err(|e| e.to_string())?;
        let Some(first) = children.first() else {
            return Err(format!("app {} has no windows", self.app.name));
        };
        self.tree.scan(first, "#root");
        self.is_scan = true;
        Ok(())
    }

    pub fn app(&self) -> &App {
        &self.app
    }

    pub fn tree(&self) -> &UITree {
        &self.tree
    }

    pub fn tree_mut(&mut self) -> &mut UITree {
        &mut self.tree
    }
}
