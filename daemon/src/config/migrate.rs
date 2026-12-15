//! Brings a saved config.json written by an earlier version up to the shape the daemon reads. Delete a step when configs that old no longer matter.

use serde_json::Value;

/// Every step, oldest first.
pub(super) fn migrate(mut body: Value) -> Value {
    without_nulls(&mut body);
    rename_agent_commands(&mut body);
    body
}

/// A JSON null reads as the field's default, as it did for a Go map or slice: drop every null so `#[serde(default)]` fills it.
fn without_nulls(body: &mut Value) {
    match body {
        Value::Object(map) => {
            map.retain(|_, value| !value.is_null());
            map.values_mut().for_each(without_nulls);
        }
        Value::Array(items) => items.iter_mut().for_each(without_nulls),
        _ => {}
    }
}

/// Reads a config.json from before "agent" came to mean an agent file: its profiles' agentCommands take their new name, terminalAgentCommands.
fn rename_agent_commands(body: &mut Value) {
    if let Some(profiles) = body.get_mut("profiles").and_then(Value::as_array_mut) {
        for profile in profiles.iter_mut().filter_map(Value::as_object_mut) {
            if let Some(commands) = profile.remove("agentCommands") {
                profile.insert("terminalAgentCommands".into(), commands);
            }
        }
    }
}
