using Application.Health;

namespace Api.Features.Health;

/// <summary>Routes of the health feature (<c>health</c> tag in the contract).</summary>
public static class HealthEndpoints
{
    public static IEndpointRouteBuilder MapHealthEndpoints(this IEndpointRouteBuilder routes)
    {
        ArgumentNullException.ThrowIfNull(routes);
        routes.MapGet("/healthz", (IHealthService health) => TypedResults.Ok(health.Check()))
            .WithName("getHealth")
            .WithTags("health");
        return routes;
    }
}
