using Domain.Health;

namespace Application.Health;

/// <summary>Reports whether the API can serve requests.</summary>
public interface IHealthService
{
    HealthReport Check();
}

/// <inheritdoc />
public sealed class HealthService : IHealthService
{
    /// <summary>Add dependency checks (database, cache) here.</summary>
    public HealthReport Check() => new(HealthStatus.Ok);
}
