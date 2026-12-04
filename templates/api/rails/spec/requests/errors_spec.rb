RSpec.describe "Errors" do
  it "unknown routes return problem+json", :aggregate_failures do
    get "/nope"

    expect(response).to have_http_status(:not_found)
    expect(response.media_type).to eq("application/problem+json")
    expect(response.parsed_body).to eq("type" => "about:blank", "title" => "Not found", "status" => 404)
    expect(response).to match_contract
  end

  it "known paths with another method return 405 with Allow", :aggregate_failures do
    post "/healthz"

    expect(response).to have_http_status(:method_not_allowed)
    expect(response.headers["Allow"]).to eq("GET, HEAD")
    expect(response.parsed_body).to include("title" => "Method not allowed", "status" => 405)
    expect(response).to match_contract
  end

  it "unexpected errors return a problem without internals", :aggregate_failures do
    allow(HealthCheck).to receive(:new).and_raise(RuntimeError, "secret detail")

    get "/healthz"

    expect(response).to have_http_status(:internal_server_error)
    expect(response.body).not_to include("secret detail")
    expect(response).to match_contract
  end
end
