use crate::application::ApplicationError;
use crate::ports::{SanctionsEntry, SanctionsRepository};
use std::collections::HashMap;
use std::sync::Arc;

pub struct ImportSanctionsListRequest {
    pub list_source: String,
    pub list_version: String,
    pub list_data: Vec<u8>,
    pub format: String,
}

pub struct ImportSanctionsListResponse {
    pub import_id: String,
    pub entries_imported: u64,
    pub entries_updated: u64,
    pub entries_deactivated: u64,
}

pub struct SearchSanctionsListRequest {
    pub identifier: String,
    pub list_source: Option<String>,
    pub min_confidence: u32,
}

#[derive(Clone)]
pub struct SanctionsHandler {
    sanctions_repo: Arc<dyn SanctionsRepository>,
}

impl SanctionsHandler {
    pub fn new(sanctions_repo: Arc<dyn SanctionsRepository>) -> Self {
        Self { sanctions_repo }
    }

    pub async fn import(
        &self,
        req: ImportSanctionsListRequest,
    ) -> Result<ImportSanctionsListResponse, ApplicationError> {
        let entries = parse_sanctions_data(&req.list_data, &req.format)?;
        let (imported, updated, deactivated) = self
            .sanctions_repo
            .import(&req.list_source, &req.list_version, entries)
            .await?;
        Ok(ImportSanctionsListResponse {
            import_id: uuid::Uuid::new_v4().to_string(),
            entries_imported: imported,
            entries_updated: updated,
            entries_deactivated: deactivated,
        })
    }

    pub async fn search(
        &self,
        req: SearchSanctionsListRequest,
    ) -> Result<Vec<SanctionsEntry>, ApplicationError> {
        self.sanctions_repo
            .search(&req.identifier, req.list_source.as_deref(), req.min_confidence)
            .await
            .map_err(Into::into)
    }
}

fn parse_sanctions_data(data: &[u8], format: &str) -> Result<Vec<SanctionsEntry>, ApplicationError> {
    match format.to_lowercase().as_str() {
        "csv" => parse_csv(data),
        "json" => parse_json(data),
        "xml" => parse_xml(data),
        _ => Err(ApplicationError::Validation(format!(
            "Unsupported format: {}",
            format
        ))),
    }
}

fn parse_csv(data: &[u8]) -> Result<Vec<SanctionsEntry>, ApplicationError> {
    let mut entries = Vec::new();
    let text = std::str::from_utf8(data)
        .map_err(|e| ApplicationError::Validation(format!("Invalid UTF-8: {}", e)))?;
    let mut reader = csv::Reader::from_reader(text.as_bytes());
    for result in reader.records() {
        let record = result.map_err(|e| ApplicationError::Validation(format!("CSV parse error: {}", e)))?;
        let identifier = record.get(0).unwrap_or("").to_string();
        let identifier_type = record.get(1).unwrap_or("").to_string();
        let list_source = record.get(2).unwrap_or("").to_string();
        let list_category = record.get(3).unwrap_or("").to_string();
        if identifier.is_empty() {
            continue;
        }
        entries.push(SanctionsEntry {
            id: uuid::Uuid::new_v4().to_string(),
            identifier,
            identifier_type,
            list_source,
            list_category,
            active: true,
            metadata: HashMap::new(),
        });
    }
    Ok(entries)
}

fn parse_json(data: &[u8]) -> Result<Vec<SanctionsEntry>, ApplicationError> {
    #[derive(serde::Deserialize)]
    struct JsonEntry {
        identifier: String,
        #[serde(default)]
        identifier_type: String,
        #[serde(default)]
        list_source: String,
        #[serde(default)]
        list_category: String,
        #[serde(default)]
        metadata: HashMap<String, String>,
    }

    let parsed: Vec<JsonEntry> = serde_json::from_slice(data)
        .map_err(|e| ApplicationError::Validation(format!("JSON parse error: {}", e)))?;

    Ok(parsed
        .into_iter()
        .map(|e| SanctionsEntry {
            id: uuid::Uuid::new_v4().to_string(),
            identifier: e.identifier,
            identifier_type: e.identifier_type,
            list_source: e.list_source,
            list_category: e.list_category,
            active: true,
            metadata: e.metadata,
        })
        .collect())
}

fn parse_xml(data: &[u8]) -> Result<Vec<SanctionsEntry>, ApplicationError> {
    // Minimal XML parser for sanctions lists
    let text = std::str::from_utf8(data)
        .map_err(|e| ApplicationError::Validation(format!("Invalid UTF-8: {}", e)))?;
    let mut entries = Vec::new();

    // Simple heuristic: look for <entry> or <sanction> tags
    let re = regex::Regex::new(r"<(?:(?:entry)|(?:sanction))[^>]*>(.*?)</(?:(?:entry)|(?:sanction))>")
        .map_err(|e| ApplicationError::Validation(format!("Regex error: {}", e)))?;

    for cap in re.captures_iter(text) {
        let inner = cap.get(1).map(|m| m.as_str()).unwrap_or("");
        let identifier = extract_xml_tag(inner, "identifier")
            .or_else(|| extract_xml_tag(inner, "name"))
            .unwrap_or_default();
        if identifier.is_empty() {
            continue;
        }
        let identifier_type = extract_xml_tag(inner, "identifierType").unwrap_or_default();
        let list_source = extract_xml_tag(inner, "listSource").unwrap_or_default();
        let list_category = extract_xml_tag(inner, "category").unwrap_or_default();
        entries.push(SanctionsEntry {
            id: uuid::Uuid::new_v4().to_string(),
            identifier,
            identifier_type,
            list_source,
            list_category,
            active: true,
            metadata: HashMap::new(),
        });
    }

    Ok(entries)
}

fn extract_xml_tag(xml: &str, tag: &str) -> Option<String> {
    let open = format!("<{}>", tag);
    let close = format!("</{}>", tag);
    let start = xml.find(&open)? + open.len();
    let end = xml[start..].find(&close)?;
    Some(xml[start..start + end].trim().to_string())
}
