//! HTTP transport: router, middleware and handlers.

mod health;
mod problem;

use std::time::Duration;

use axum::{Router, http::StatusCode, routing::get};
use tower_http::{
    request_id::{MakeRequestUuid, PropagateRequestIdLayer, SetRequestIdLayer},
    timeout::TimeoutLayer,
    trace::{DefaultMakeSpan, DefaultOnResponse, TraceLayer},
};
use tracing::Level;

pub use problem::Problem;

use crate::service::health::HealthService;

/// Shared state handed to handlers.
#[derive(Debug, Clone, Default)]
pub struct AppState {
    pub health: HealthService,
}

/// Builds the router with middleware. Unknown routes and methods return
/// `application/problem+json`.
pub fn router(state: AppState) -> Router {
    Router::new()
        .route("/healthz", get(health::get))
        .fallback(|| async { Problem::new(StatusCode::NOT_FOUND, "Not found") })
        .method_not_allowed_fallback(|| async {
            Problem::new(StatusCode::METHOD_NOT_ALLOWED, "Method not allowed")
        })
        .with_state(state)
        .layer(TimeoutLayer::with_status_code(
            StatusCode::REQUEST_TIMEOUT,
            Duration::from_secs(30),
        ))
        .layer(
            TraceLayer::new_for_http()
                .make_span_with(DefaultMakeSpan::new().level(Level::INFO))
                .on_response(DefaultOnResponse::new().level(Level::INFO)),
        )
        .layer(PropagateRequestIdLayer::x_request_id())
        .layer(SetRequestIdLayer::x_request_id(MakeRequestUuid))
}
