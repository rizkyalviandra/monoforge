require "api_config"

RSpec.describe ApiConfig do
  describe ".load" do
    {
      {} => { port: 8080, log_level: "info" },
      { "API_PORT" => "9000" } => { port: 9000, log_level: "info" },
      { "PORT" => "7000" } => { port: 7000, log_level: "info" },
      { "LOG_LEVEL" => "DEBUG" } => { port: 8080, log_level: "debug" },
      { "API_PORT" => "65535", "LOG_LEVEL" => "error" } => { port: 65_535, log_level: "error" }
    }.each do |env, want|
      it "loads #{env.inspect}" do
        expect(described_class.load(env)).to eq(want)
      end
    end

    {
      { "API_PORT" => "abc" } => /API_PORT/,
      { "API_PORT" => "0" } => /API_PORT/,
      { "API_PORT" => "70000" } => /API_PORT/,
      { "LOG_LEVEL" => "loud" } => /LOG_LEVEL/
    }.each do |env, message|
      it "rejects #{env.inspect}" do
        expect { described_class.load(env) }.to raise_error(ApiConfig::Invalid, message)
      end
    end
  end
end
