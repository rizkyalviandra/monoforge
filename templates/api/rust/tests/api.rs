//! Integration tests against the full router (no network).

mod contract;

use axum::{
    body::Body,
    http::{Method, Request, StatusCode, header},
};
use http_body_util::BodyExt;
use tower::ServiceExt;

use api_lib::http::{AppState, router};

async fn send(method: Method, uri: &str) -> (StatusCode, String, serde_json::Value) {
    let request = Request::builder()
        .method(method.clone())
        .uri(uri)
        .body(Body::empty())
        .expect("valid request");
    let response = router(AppState::default())
        .oneshot(request)
        .await
        .expect("router is infallible");
    let status = response.status();
    let content_type = response
        .headers()
        .get(header::CONTENT_TYPE)
        .and_then(|v| v.to_str().ok())
        .unwrap_or_default()
        .to_owned();
    let body = response
        .into_body()
        .collect()
        .await
        .expect("body")
        .to_bytes();
    contract::check(method.as_str(), uri, status.as_u16(), &content_type, &body);
    (
        status,
        content_type,
        serde_json::from_slice(&body).expect("JSON body"),
    )
}

#[tokio::test]
async fn routes() {
    let cases = [
        (
            Method::GET,
            "/healthz",
            StatusCode::OK,
            "application/json",
            serde_json::json!({"status": "ok"}),
        ),
        (
            Method::GET,
            "/nope",
            StatusCode::NOT_FOUND,
            "application/problem+json",
            serde_json::json!({"type": "about:blank", "title": "Not found", "status": 404}),
        ),
        (
            Method::POST,
            "/healthz",
            StatusCode::METHOD_NOT_ALLOWED,
            "application/problem+json",
            serde_json::json!({"type": "about:blank", "title": "Method not allowed", "status": 405}),
        ),
    ];
    for (method, uri, want_status, want_type, want_body) in cases {
        let (status, content_type, body) = send(method.clone(), uri).await;
        assert_eq!(status, want_status, "{method} {uri}");
        assert_eq!(content_type, want_type, "{method} {uri}");
        assert_eq!(body, want_body, "{method} {uri}");
    }
}
