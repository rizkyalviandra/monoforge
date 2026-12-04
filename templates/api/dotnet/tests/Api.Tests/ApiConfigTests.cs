using Api.Platform;
using Microsoft.Extensions.Logging;

namespace Api.Tests;

public sealed class ApiConfigTests
{
    [Theory]
    [InlineData(null, null, 8080, LogLevel.Information)]
    [InlineData("9000", null, 9000, LogLevel.Information)]
    [InlineData(null, "DEBUG", 8080, LogLevel.Debug)]
    [InlineData(null, "warn", 8080, LogLevel.Warning)]
    [InlineData("65535", "error", 65535, LogLevel.Error)]
    public void LoadsValidValues(string? port, string? level, int wantPort, LogLevel wantLevel)
    {
        var got = ApiConfig.Load(Env(port, level));

        Assert.Equal(new ApiConfig(wantPort, wantLevel), got);
    }

    [Theory]
    [InlineData("abc", null, "API_PORT")]
    [InlineData("0", null, "API_PORT")]
    [InlineData("70000", null, "API_PORT")]
    [InlineData("-1", null, "API_PORT")]
    [InlineData(null, "loud", "LOG_LEVEL")]
    public void RejectsInvalidValues(string? port, string? level, string wantVariable)
    {
        var ex = Assert.Throws<ConfigException>(() => ApiConfig.Load(Env(port, level)));

        Assert.StartsWith(wantVariable, ex.Message, StringComparison.Ordinal);
    }

    private static Func<string, string?> Env(string? port, string? level) =>
        key => key switch
        {
            "API_PORT" => port,
            "LOG_LEVEL" => level,
            _ => null,
        };
}
