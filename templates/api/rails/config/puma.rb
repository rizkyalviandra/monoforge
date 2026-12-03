# Puma configuration. https://puma.io/puma/Puma/DSL.html

threads_count = ENV.fetch("RAILS_MAX_THREADS", 3)
threads threads_count, threads_count

# API_PORT matches the other API slots; PORT is what most hosts set.
port ENV.fetch("API_PORT") { ENV.fetch("PORT", 8080) }

plugin :tmp_restart

pidfile ENV["PIDFILE"] if ENV["PIDFILE"]
