use crate::domain::health::{Health, HealthStatus};

/// Reports whether the API can serve requests.
#[derive(Debug, Clone, Default)]
pub struct HealthService;

impl HealthService {
    /// Add dependency checks (database, cache) here.
    #[must_use]
    pub fn check(&self) -> Health {
        Health {
            status: HealthStatus::Ok,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reports_ok() {
        assert_eq!(HealthService.check().status, HealthStatus::Ok);
    }
}
