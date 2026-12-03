require "json"
require "logger"
require "time"

# Formats each log line as one JSON object: {"time","level","msg"}.
# Tags added by TaggedLogging (e.g. the request id) are part of "msg".
class JsonLogFormatter < Logger::Formatter
  def call(severity, time, _progname, message)
    "#{JSON.generate(time: time.utc.iso8601(3), level: severity.downcase, msg: msg2str(message).strip)}\n"
  end
end
