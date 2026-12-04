RSpec.describe HealthCheck do
  it "reports ok" do
    expect(described_class.new.call).to have_attributes(status: "ok")
  end
end
