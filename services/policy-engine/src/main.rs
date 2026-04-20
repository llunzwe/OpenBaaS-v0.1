use policy_engine::adapters::grpc::PolicyEngineGrpcService;
use policy_engine::adapters::in_memory::{
    InMemoryDecisionRepository, InMemoryExceptionRepository, InMemoryFreezeRepository,
    InMemoryMetricsStore, InMemoryPolicySetRepository, InMemoryRateLimitStore,
    InMemoryRuleRepository, InMemorySanctionsRepository, InMemoryValueThresholdStore,
};
use policy_engine::application::decisions::DecisionsHandler;
use policy_engine::application::evaluate::EvaluateTransactionHandler;
use policy_engine::application::exceptions::ExceptionsHandler;
use policy_engine::application::freeze::FreezeHandler;
use policy_engine::application::metrics::MetricsHandler;
use policy_engine::application::policy_sets::PolicySetHandler;
use policy_engine::application::rules::RulesHandler;
use policy_engine::application::sanctions::SanctionsHandler;
use std::net::SocketAddr;
use std::sync::Arc;
use tokio::signal;
use tonic::transport::Server;
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt};

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing_subscriber::registry()
        .with(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "policy_engine=info".into()),
        )
        .with(tracing_subscriber::fmt::layer().json())
        .init();

    let addr: SocketAddr = std::env::var("POLICY_ENGINE_ADDR")
        .unwrap_or_else(|_| "0.0.0.0:50051".to_string())
        .parse()?;

    tracing::info!(%addr, "Starting Policy Engine gRPC server");

    // In-memory repositories for standalone deployment
    let rule_repo = Arc::new(InMemoryRuleRepository::default());
    let decision_repo = Arc::new(InMemoryDecisionRepository::default());
    let exception_repo = Arc::new(InMemoryExceptionRepository::default());
    let sanctions_repo = Arc::new(InMemorySanctionsRepository::default());
    let freeze_repo = Arc::new(InMemoryFreezeRepository::default());
    let rate_limit_store = Arc::new(InMemoryRateLimitStore::default());
    let value_threshold_store = Arc::new(InMemoryValueThresholdStore::default());
    let policy_set_repo = Arc::new(InMemoryPolicySetRepository::default());
    let metrics_store = Arc::new(InMemoryMetricsStore::default());

    let evaluate_handler = EvaluateTransactionHandler::new(
        rule_repo.clone(),
        decision_repo.clone(),
        exception_repo.clone(),
        sanctions_repo.clone(),
        freeze_repo.clone(),
        rate_limit_store.clone(),
        value_threshold_store.clone(),
    )
    .with_metrics_store(metrics_store.clone());
    let rules_handler = RulesHandler::new(rule_repo);
    let exceptions_handler = ExceptionsHandler::new(exception_repo);
    let freeze_handler = FreezeHandler::new(freeze_repo);
    let policy_set_handler = PolicySetHandler::new(policy_set_repo);
    let decisions_handler = DecisionsHandler::new(decision_repo);
    let sanctions_handler = SanctionsHandler::new(sanctions_repo);
    let metrics_handler = MetricsHandler::new(metrics_store);

    let grpc_service = PolicyEngineGrpcService::new(
        evaluate_handler,
        rules_handler,
        exceptions_handler,
        freeze_handler,
        policy_set_handler,
        decisions_handler,
        sanctions_handler,
        metrics_handler,
    );

    let server = sovereign_gen::control::policy::v1::policy_engine_service_server::PolicyEngineServiceServer::new(
        grpc_service,
    );

    Server::builder()
        .add_service(server)
        .serve_with_shutdown(addr, shutdown_signal())
        .await?;

    tracing::info!("Policy Engine gRPC server shut down gracefully");
    Ok(())
}

async fn shutdown_signal() {
    let ctrl_c = async {
        signal::ctrl_c()
            .await
            .expect("Failed to install Ctrl+C handler");
    };

    #[cfg(unix)]
    let terminate = async {
        signal::unix::signal(signal::unix::SignalKind::terminate())
            .expect("Failed to install signal handler")
            .recv()
            .await;
    };

    #[cfg(not(unix))]
    let terminate = std::future::pending::<()>();

    tokio::select! {
        _ = ctrl_c => tracing::info!("Received SIGINT, shutting down"),
        _ = terminate => tracing::info!("Received SIGTERM, shutting down"),
    }
}
