# Reports whether the API can serve requests. Add dependency checks here.
class HealthCheck
  Result = Data.define(:status)

  def call
    Result.new(status: "ok")
  end
end
