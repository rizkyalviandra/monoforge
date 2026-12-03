class ApplicationController < ActionController::API
  rescue_from StandardError do |error|
    Rails.logger.error("#{error.class}: #{error.message}")
    render_problem(:internal_server_error, "Internal server error")
  end

  private

  # RFC 9457 problem details, matching Problem.yaml in packages/contracts.
  def render_problem(status, title, detail: nil)
    code = Rack::Utils.status_code(status)
    body = { type: "about:blank", title:, status: code, detail: }.compact
    render json: body, status: code, content_type: "application/problem+json"
  end
end
