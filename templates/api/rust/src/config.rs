//! Configuration from environment variables.

use thiserror::Error;

/// Runtime configuration for the API.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Config {
    pub port: u16,
    pub log_level: String,
}

/// An environment variable has an invalid value.
#[derive(Debug, Error, PartialEq, Eq)]
pub enum ConfigError {
    #[error("API_PORT must be 1-65535, got {0:?}")]
    Port(String),
    #[error("LOG_LEVEL must be debug, info, warn or error, got {0:?}")]
    LogLevel(String),
}

impl Config {
    /// Reads configuration through `getenv`, so tests need no process state.
    ///
    /// # Errors
    ///
    /// Returns [`ConfigError`] when a variable is set to an invalid value.
    pub fn load(getenv: impl Fn(&str) -> Option<String>) -> Result<Self, ConfigError> {
        let raw_port = getenv("API_PORT").unwrap_or_else(|| "8080".to_owned());
        let port = raw_port
            .parse::<u16>()
            .ok()
            .filter(|p| *p != 0)
            .ok_or_else(|| ConfigError::Port(raw_port.clone()))?;

        let log_level = getenv("LOG_LEVEL")
            .unwrap_or_else(|| "info".to_owned())
            .to_lowercase();
        if !matches!(log_level.as_str(), "debug" | "info" | "warn" | "error") {
            return Err(ConfigError::LogLevel(log_level));
        }

        Ok(Self { port, log_level })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn env(pairs: &[(&str, &str)]) -> impl Fn(&str) -> Option<String> {
        let pairs: Vec<(String, String)> = pairs
            .iter()
            .map(|(k, v)| ((*k).to_owned(), (*v).to_owned()))
            .collect();
        move |key| pairs.iter().find(|(k, _)| k == key).map(|(_, v)| v.clone())
    }

    #[test]
    fn loads_valid_values() {
        let cases = [
            (vec![], 8080, "info"),
            (vec![("API_PORT", "9000")], 9000, "info"),
            (vec![("LOG_LEVEL", "DEBUG")], 8080, "debug"),
        ];
        for (pairs, port, level) in cases {
            let got = Config::load(env(&pairs)).expect("valid config");
            assert_eq!(
                got,
                Config {
                    port,
                    log_level: level.to_owned()
                },
                "{pairs:?}"
            );
        }
    }

    #[test]
    fn rejects_invalid_values() {
        let cases = [
            (
                vec![("API_PORT", "abc")],
                ConfigError::Port("abc".to_owned()),
            ),
            (vec![("API_PORT", "0")], ConfigError::Port("0".to_owned())),
            (
                vec![("API_PORT", "70000")],
                ConfigError::Port("70000".to_owned()),
            ),
            (
                vec![("LOG_LEVEL", "loud")],
                ConfigError::LogLevel("loud".to_owned()),
            ),
        ];
        for (pairs, want) in cases {
            assert_eq!(Config::load(env(&pairs)), Err(want), "{pairs:?}");
        }
    }
}
