class HealthController < ApplicationController
  def show
    render json: HealthCheck.new.call
  end
end
