class ErrorsController < ApplicationController
  def not_found
    render_problem(:not_found, "Not found")
  end
end
