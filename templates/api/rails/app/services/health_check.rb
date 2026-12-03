# Reports whether the API can serve requests. Add dependency checks here.
# Returns a body matching Health.yaml in packages/contracts.
class HealthCheck
  def call
    { status: "ok" }
  end
end
