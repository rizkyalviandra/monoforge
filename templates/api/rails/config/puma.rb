# Puma configuration. https://puma.io/puma/Puma/DSL.html

threads_count = ENV.fetch("RAILS_MAX_THREADS", 3)
threads threads_count, threads_count

# API_PORT matches the other API slots; PORT is what most hosts set.
require_relative "../lib/api_config"
port ApiConfig.load!(ENV)[:port]

plugin :tmp_restart

pidfile ENV["PIDFILE"] if ENV["PIDFILE"]
