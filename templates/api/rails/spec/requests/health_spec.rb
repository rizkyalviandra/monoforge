RSpec.describe "Health" do
  it "GET /healthz returns ok", :aggregate_failures do
    get "/healthz"

    expect(response).to have_http_status(:ok)
    expect(response.media_type).to eq("application/json")
    expect(response.parsed_body).to eq("status" => "ok")
    expect(response).to match_contract
  end
end
