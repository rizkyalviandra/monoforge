require "json_log_formatter"

RSpec.describe JsonLogFormatter do
  it "writes one JSON object per line", :aggregate_failures do
    line = described_class.new.call("INFO", Time.utc(2026, 1, 2, 3, 4, 5), nil, "hello\n")

    expect(line).to end_with("\n")
    expect(JSON.parse(line)).to eq("time" => "2026-01-02T03:04:05.000Z", "level" => "info", "msg" => "hello")
  end
end
