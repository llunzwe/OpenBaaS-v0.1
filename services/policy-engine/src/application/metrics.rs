use crate::application::ApplicationError;
use crate::ports::{MetricsSnapshot, MetricsStore};
use chrono::Utc;
use std::sync::Arc;

pub struct GetMetricsRequest {
    pub tenant_id: String,
    pub start_time: Option<chrono::DateTime<chrono::Utc>>,
    pub end_time: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Clone)]
pub struct MetricsHandler {
    metrics_store: Arc<dyn MetricsStore>,
}

impl MetricsHandler {
    pub fn new(metrics_store: Arc<dyn MetricsStore>) -> Self {
        Self { metrics_store }
    }

    pub async fn get(&self, req: GetMetricsRequest) -> Result<MetricsSnapshot, ApplicationError> {
        self.metrics_store
            .get_metrics(&req.tenant_id, req.start_time, req.end_time)
            .await
            .map_err(Into::into)
    }

    pub async fn record_evaluation(
        &self,
        tenant_id: &str,
        rule_id: &str,
        rule_name: &str,
        decision: &str,
        latency_micros: i64,
        cache_hit: bool,
    ) -> Result<(), ApplicationError> {
        self.metrics_store
            .record_evaluation(tenant_id, rule_id, rule_name, decision, latency_micros, cache_hit)
            .await
            .map_err(Into::into)
    }
}
