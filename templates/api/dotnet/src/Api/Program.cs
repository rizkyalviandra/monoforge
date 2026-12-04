using System.Text.Json;
using System.Text.Json.Serialization;
using Api.Features.Health;
using Api.Platform;
using Application.Health;
using Microsoft.AspNetCore.Http.Timeouts;

ApiConfig config;
try
{
    config = ApiConfig.Load(Environment.GetEnvironmentVariable);
}
catch (ConfigException ex)
{
    await Console.Error.WriteLineAsync($"api: {ex.Message}");
    return 1;
}

var builder = WebApplication.CreateBuilder(args);
builder.WebHost.ConfigureKestrel(kestrel => kestrel.ListenAnyIP(config.Port));
builder.Logging.ClearProviders()
    .AddJsonConsole(json => json.IncludeScopes = true)
    .SetMinimumLevel(config.LogLevel);

builder.Services.AddProblemDetails();
builder.Services.AddRequestTimeouts(timeouts => timeouts.DefaultPolicy = new RequestTimeoutPolicy
{
    Timeout = TimeSpan.FromSeconds(30),
    TimeoutStatusCode = StatusCodes.Status408RequestTimeout,
});
builder.Services.ConfigureHttpJsonOptions(json =>
    json.SerializerOptions.Converters.Add(new JsonStringEnumConverter(JsonNamingPolicy.CamelCase)));
builder.Services.AddSingleton<IHealthService, HealthService>();

var app = builder.Build();
app.UseRequestId();
app.UseExceptionHandler();
app.UseProblemStatusPages();
app.UseRequestTimeouts();
app.MapHealthEndpoints();

await app.RunAsync();
return 0;
