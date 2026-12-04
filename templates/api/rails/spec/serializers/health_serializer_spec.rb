RSpec.describe HealthSerializer do
  it "renders the contract's Health schema" do
    health = HealthCheck::Result.new(status: "ok")

    expect(described_class.new(health).as_json).to eq(status: "ok")
  end
end
