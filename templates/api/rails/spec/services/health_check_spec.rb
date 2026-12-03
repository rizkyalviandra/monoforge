RSpec.describe HealthCheck do
  it "reports ok" do
    expect(described_class.new.call).to eq(status: "ok")
  end
end
