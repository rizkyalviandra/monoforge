//! Checks HTTP responses against the `OpenAPI` contract in
//! `packages/contracts/openapi.yaml`, so the API cannot drift from it unnoticed.

use std::{
    path::{Path, PathBuf},
    sync::OnceLock,
};

use serde_json::{Map, Value, json};

const SPEC_PATH: &str = "packages/contracts/openapi.yaml";

static SPEC: OnceLock<Value> = OnceLock::new();

fn spec() -> &'static Value {
    SPEC.get_or_init(|| {
        let path = find_up(Path::new(SPEC_PATH));
        let raw = std::fs::read_to_string(&path)
            .unwrap_or_else(|err| panic!("read {}: {err}", path.display()));
        serde_saphyr::from_str(&raw).unwrap_or_else(|err| panic!("parse {}: {err}", path.display()))
    })
}

fn find_up(rel: &Path) -> PathBuf {
    let start = std::env::current_dir().expect("current directory");
    start
        .ancestors()
        .map(|dir| dir.join(rel))
        .find(|candidate| candidate.exists())
        .unwrap_or_else(|| panic!("{} not found above {}", rel.display(), start.display()))
}

/// Matches a concrete path such as `/notes/42` to a template such as `/notes/{id}`.
fn matches(template: &str, path: &str) -> bool {
    let want: Vec<&str> = template.trim_matches('/').split('/').collect();
    let got: Vec<&str> = path.trim_matches('/').split('/').collect();
    want.len() == got.len()
        && want
            .iter()
            .zip(&got)
            .all(|(w, g)| w.starts_with('{') || w == g)
}

fn operation<'a>(spec: &'a Value, method: &str, path: &str) -> Option<&'a Value> {
    spec.get("paths")?
        .as_object()?
        .iter()
        .find(|(template, _)| matches(template, path))
        .and_then(|(_, item)| item.get(method))
}

fn response_schema(
    method: &str,
    path: &str,
    status: u16,
    media_type: &str,
) -> Result<Value, String> {
    let Some(op) = operation(spec(), method, path) else {
        if media_type != "application/problem+json" {
            return Err(
                "route is not in the contract, so it must answer application/problem+json".into(),
            );
        }
        return Ok(json!({ "$ref": "#/components/schemas/Problem" }));
    };
    let responses = &op["responses"];
    let code = status.to_string();
    let response = responses
        .get(&code)
        .or_else(|| responses.get(format!("{}XX", &code[..1])))
        .or_else(|| responses.get("default"))
        .ok_or_else(|| format!("status {code} is not documented"))?;
    response
        .get("content")
        .and_then(|content| content.get(media_type))
        .and_then(|media| media.get("schema"))
        .cloned()
        .ok_or_else(|| format!("content type {media_type:?} is not documented for status {code}"))
}

/// Panics when a response is not described by the contract: an undocumented
/// status or content type, or a body that does not match the schema. Routes
/// the contract does not define must answer with the `Problem` schema.
pub fn check(method: &str, path: &str, status: u16, content_type: &str, body: &[u8]) {
    let media_type = content_type.split(';').next().unwrap_or_default().trim();
    let method = method.to_lowercase();
    let schema = response_schema(&method, path, status, media_type)
        .unwrap_or_else(|err| panic!("contract: {method} {path} -> {status} {media_type}: {err}"));

    // OpenAPI 3.1 schemas are JSON Schema 2020-12; components.schemas become $defs.
    let mut root = match schema {
        Value::Object(map) => map,
        _ => Map::new(),
    };
    root.insert(
        "$schema".into(),
        json!("https://json-schema.org/draft/2020-12/schema"),
    );
    root.insert("$defs".into(), spec()["components"]["schemas"].clone());
    let root: Value = serde_json::from_str(
        &Value::Object(root)
            .to_string()
            .replace("#/components/schemas/", "#/$defs/"),
    )
    .expect("schema is valid JSON");

    let validator = jsonschema::draft202012::new(&root)
        .unwrap_or_else(|err| panic!("contract schema is invalid: {err}"));
    let instance: Value =
        serde_json::from_slice(body).unwrap_or_else(|err| panic!("body is not JSON: {err}"));
    let errors: Vec<String> = validator
        .iter_errors(&instance)
        .map(|err| format!("- at '{}': {err}", err.instance_path()))
        .collect();
    assert!(
        errors.is_empty(),
        "contract: {method} {path} -> {status} body does not match the contract:\n{}",
        errors.join("\n")
    );
}
