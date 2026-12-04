using System.Text.Json;
using System.Text.Json.Nodes;
using Json.Schema;
using Yaml2JsonNode;

namespace Api.Tests;

/// <summary>
/// Checks HTTP responses against the OpenAPI contract in packages/contracts/openapi.yaml,
/// so the API cannot drift from it unnoticed. A response fails when its status or content type
/// is not documented, or its body does not match the schema. Routes the contract does not define
/// must answer with the Problem schema as application/problem+json.
/// </summary>
internal static class Contract
{
    private const string SpecPath = "packages/contracts/openapi.yaml";
    private const string ProblemJson = "application/problem+json";

    private static readonly Lazy<JsonObject> _spec = new(Load);

    public static async Task AssertMatchesAsync(HttpMethod method, string path, HttpResponseMessage response, CancellationToken cancellationToken)
    {
        var mediaType = response.Content.Headers.ContentType?.MediaType ?? string.Empty;
        var status = (int)response.StatusCode;
        var where = $"{method} {path} -> {status} {mediaType}";

        var schema = ResponseSchema(method.Method, path, status, mediaType, where);

        // OpenAPI 3.1 schemas are JSON Schema 2020-12; components.schemas become $defs.
        var root = schema is JsonObject obj ? (JsonObject)obj.DeepClone() : [];
        root["$schema"] = "https://json-schema.org/draft/2020-12/schema";
        root["$defs"] = _spec.Value["components"]?["schemas"]?.DeepClone();
        var rootJson = root.ToJsonString().Replace("#/components/schemas/", "#/$defs/", StringComparison.Ordinal);

        var body = await response.Content.ReadAsStringAsync(cancellationToken);
        using var instance = JsonDocument.Parse(body);
        var results = JsonSchema.FromText(rootJson).Evaluate(
            instance.RootElement,
            new EvaluationOptions { OutputFormat = OutputFormat.List });
        if (!results.IsValid)
        {
            var errors = (results.Details ?? [])
                .Where(detail => detail.Errors is { Count: > 0 })
                .SelectMany(detail => detail.Errors!.Values.Select(error => $"- at '{detail.InstanceLocation}': {error}"));
            Assert.Fail($"contract: {where} body does not match the contract:\n{string.Join('\n', errors)}");
        }
    }

    private static JsonNode? ResponseSchema(string method, string path, int status, string mediaType, string where)
    {
        var operation = Operation(method, path);
        if (operation is null)
        {
            if (mediaType != ProblemJson)
            {
                Assert.Fail($"contract: {where}: route is not in the contract, so it must answer {ProblemJson}");
            }

            return new JsonObject { ["$ref"] = "#/components/schemas/Problem" };
        }

        var responses = operation["responses"];
        var code = status.ToString(System.Globalization.CultureInfo.InvariantCulture);
        var response = responses?[code] ?? responses?[$"{code[0]}XX"] ?? responses?["default"];
        if (response is null)
        {
            Assert.Fail($"contract: {where}: status {code} is not documented");
        }

        var schema = response["content"]?[mediaType]?["schema"];
        if (schema is null)
        {
            Assert.Fail($"contract: {where}: content type \"{mediaType}\" is not documented for status {code}");
        }

        return schema;
    }

    /// <summary>Finds the operation for a concrete path such as /notes/42, matching templates like /notes/{id}.</summary>
    private static JsonObject? Operation(string method, string path)
    {
        var paths = _spec.Value["paths"]?.AsObject() ?? [];
        foreach (var (template, item) in paths)
        {
            if (Matches(template, path))
            {
                return item?.AsObject()
                    .FirstOrDefault(op => string.Equals(op.Key, method, StringComparison.OrdinalIgnoreCase))
                    .Value as JsonObject;
            }
        }

        return null;
    }

    private static bool Matches(string template, string path)
    {
        var want = template.Trim('/').Split('/');
        var got = path.Trim('/').Split('/');
        return want.Length == got.Length
            && want.Zip(got).All(pair => pair.First.StartsWith('{') || pair.First == pair.Second);
    }

    private static JsonObject Load()
    {
        var file = FindUp(SpecPath);
        var yaml = YamlSerializer.Parse(File.ReadAllText(file));
        return yaml.ToJsonNode().FirstOrDefault()?.AsObject()
            ?? throw new InvalidOperationException($"{file} is empty");
    }

    private static string FindUp(string relative)
    {
        for (var dir = new DirectoryInfo(Directory.GetCurrentDirectory()); dir is not null; dir = dir.Parent)
        {
            var candidate = Path.Combine(dir.FullName, relative);
            if (File.Exists(candidate))
            {
                return candidate;
            }
        }

        throw new FileNotFoundException($"{relative} not found above {Directory.GetCurrentDirectory()}");
    }
}
