# Validates API_PORT and LOG_LEVEL at boot, like the other API slots, so a
# typo stops the app with a clear message instead of a confusing failure.
module ApiConfig
  LOG_LEVELS = %w[debug info warn error].freeze

  class Invalid < StandardError; end

  module_function

  # Returns { port:, log_level: } or raises ApiConfig::Invalid.
  def load(env)
    { port: port(env), log_level: log_level(env) }
  end

  def port(env)
    raw = env.fetch("API_PORT") { env.fetch("PORT", "8080") }
    value = Integer(raw, 10, exception: false)
    raise Invalid, "API_PORT must be 1-65535, got #{raw.inspect}" unless value&.between?(1, 65_535)

    value
  end

  def log_level(env)
    raw = env.fetch("LOG_LEVEL", "info")
    value = raw.downcase
    raise Invalid, "LOG_LEVEL must be debug, info, warn or error, got #{raw.inspect}" unless LOG_LEVELS.include?(value)

    value
  end

  # Loads the configuration or exits with the message on stderr.
  def load!(env)
    load(env)
  rescue Invalid => e
    # A boot-time config error must stop the process with a clear message, not a stack trace.
    abort("api: #{e.message}") # rubocop:disable Rails/Exit
  end
end
