# Renders a HealthCheck::Result as the Health schema in packages/contracts.
# Serializers own the JSON shape, so services return plain Ruby objects.
class HealthSerializer
  def initialize(health)
    @health = health
  end

  def as_json(*)
    { status: @health.status }
  end
end
