class ErrorsController < ApplicationController
  METHODS = %w[GET HEAD POST PUT PATCH DELETE OPTIONS].freeze

  # Unknown path: 404. Known path with another method: 405 with Allow.
  def not_found
    allowed = allowed_methods(request.path)
    if allowed.empty?
      render_problem(:not_found, "Not found")
    else
      response.headers["Allow"] = allowed.join(", ")
      render_problem(:method_not_allowed, "Method not allowed")
    end
  end

  private

  # Methods that have a real route for this path (the catch-all excluded).
  def allowed_methods(path)
    METHODS.select do |method|
      Rails.application.routes.recognize_path(path, method:)[:controller] != "errors"
    rescue ActionController::RoutingError
      false
    end
  end
end
