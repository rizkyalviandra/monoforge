use axum::{Json, extract::State};

use super::AppState;
use crate::domain::health::Health;

pub async fn get(State(state): State<AppState>) -> Json<Health> {
    Json(state.health.check())
}
