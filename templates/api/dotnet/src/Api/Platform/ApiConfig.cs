using System.Globalization;

namespace Api.Platform;

/// <summary>Runtime configuration read from environment variables.</summary>
public sealed record ApiConfig(int Port, LogLevel LogLevel)
{
    /// <summary>Reads configuration through <paramref name="getenv"/>, so tests need no process state.</summary>
    /// <exception cref="ConfigException">A variable is set to an invalid value.</exception>
    public static ApiConfig Load(Func<string, string?> getenv)
    {
        ArgumentNullException.ThrowIfNull(getenv);

        var rawPort = getenv("API_PORT") ?? "8080";
        if (!int.TryParse(rawPort, NumberStyles.None, CultureInfo.InvariantCulture, out var port) || port is < 1 or > 65535)
        {
            throw new ConfigException($"API_PORT must be 1-65535, got \"{rawPort}\"");
        }

        var rawLevel = getenv("LOG_LEVEL") ?? "info";
        var level = rawLevel.ToUpperInvariant() switch
        {
            "DEBUG" => LogLevel.Debug,
            "INFO" => LogLevel.Information,
            "WARN" => LogLevel.Warning,
            "ERROR" => LogLevel.Error,
            _ => throw new ConfigException($"LOG_LEVEL must be debug, info, warn or error, got \"{rawLevel}\""),
        };

        return new ApiConfig(port, level);
    }
}

/// <summary>An environment variable has an invalid value.</summary>
public sealed class ConfigException : Exception
{
    public ConfigException()
    {
    }

    public ConfigException(string message)
        : base(message)
    {
    }

    public ConfigException(string message, Exception innerException)
        : base(message, innerException)
    {
    }
}
