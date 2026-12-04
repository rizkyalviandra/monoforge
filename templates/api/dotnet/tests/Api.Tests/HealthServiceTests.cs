using Application.Health;
using Domain.Health;

namespace Api.Tests;

public sealed class HealthServiceTests
{
    [Fact]
    public void ReportsOk()
    {
        Assert.Equal(new HealthReport(HealthStatus.Ok), new HealthService().Check());
    }
}
