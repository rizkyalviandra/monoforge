class HealthController < ApplicationController
  def show
    render json: HealthSerializer.new(HealthCheck.new.call)
  end
end
