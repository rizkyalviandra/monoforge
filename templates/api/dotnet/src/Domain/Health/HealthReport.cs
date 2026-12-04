namespace Domain.Health;

/// <summary>Health status values allowed by the contract (<c>Health</c> schema).</summary>
public enum HealthStatus
{
    Ok,
}

/// <summary>Body of <c>GET /healthz</c>.</summary>
public sealed record HealthReport(HealthStatus Status);
