using System.Net;
using System.Text.Json;
using Api.Platform;
using Microsoft.AspNetCore.Mvc.Testing;

namespace Api.Tests;

/// <summary>Integration tests against the full pipeline (in-memory server, no network).</summary>
public sealed class RoutesTests(WebApplicationFactory<Program> factory) : IClassFixture<WebApplicationFactory<Program>>
{
    [Fact]
    public async Task HealthzReturnsOk()
    {
        using var client = factory.CreateClient();

        using var response = await client.GetAsync(new Uri("/healthz", UriKind.Relative), TestContext.Current.CancellationToken);

        await Contract.AssertMatchesAsync(HttpMethod.Get, "/healthz", response, TestContext.Current.CancellationToken);
        Assert.Equal(HttpStatusCode.OK, response.StatusCode);
        Assert.Equal("application/json", response.Content.Headers.ContentType?.MediaType);
        var body = await response.Content.ReadAsStringAsync(TestContext.Current.CancellationToken);
        Assert.Equal("""{"status":"ok"}""", body);
    }

    [Theory]
    [InlineData("GET", "/nope", HttpStatusCode.NotFound, "Not found")]
    [InlineData("POST", "/healthz", HttpStatusCode.MethodNotAllowed, "Method not allowed")]
    public async Task ErrorsAreProblemDetails(string method, string path, HttpStatusCode wantStatus, string wantTitle)
    {
        using var client = factory.CreateClient();
        using var request = new HttpRequestMessage(new HttpMethod(method), new Uri(path, UriKind.Relative));

        using var response = await client.SendAsync(request, TestContext.Current.CancellationToken);

        await Contract.AssertMatchesAsync(request.Method, path, response, TestContext.Current.CancellationToken);
        Assert.Equal(wantStatus, response.StatusCode);
        Assert.Equal("application/problem+json", response.Content.Headers.ContentType?.MediaType);
        using var body = JsonDocument.Parse(await response.Content.ReadAsStringAsync(TestContext.Current.CancellationToken));
        Assert.Equal("about:blank", body.RootElement.GetProperty("type").GetString());
        Assert.Equal(wantTitle, body.RootElement.GetProperty("title").GetString());
        Assert.Equal((int)wantStatus, body.RootElement.GetProperty("status").GetInt32());
    }

    [Theory]
    [InlineData("abc-123", "abc-123")]
    [InlineData(null, null)]
    public async Task PropagatesOrCreatesRequestId(string? sent, string? want)
    {
        using var client = factory.CreateClient();
        using var request = new HttpRequestMessage(HttpMethod.Get, new Uri("/healthz", UriKind.Relative));
        if (sent is not null)
        {
            request.Headers.Add(RequestId.Header, sent);
        }

        using var response = await client.SendAsync(request, TestContext.Current.CancellationToken);

        var got = Assert.Single(response.Headers.GetValues(RequestId.Header));
        if (want is null)
        {
            Assert.True(Guid.TryParse(got, out _), $"generated request id {got} is not a GUID");
        }
        else
        {
            Assert.Equal(want, got);
        }
    }
}
