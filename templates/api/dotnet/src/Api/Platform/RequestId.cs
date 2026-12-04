namespace Api.Platform;

/// <summary>Propagates <c>X-Request-Id</c>, or creates one, and adds it to every log line of the request.</summary>
public static class RequestId
{
    public const string Header = "X-Request-Id";

    private const int MaxLength = 128;

    public static IApplicationBuilder UseRequestId(this IApplicationBuilder app) =>
        app.Use(async (context, next) =>
        {
            var id = context.Request.Headers[Header].ToString();
            if (id.Length is 0 or > MaxLength)
            {
                id = Guid.NewGuid().ToString();
            }

            context.TraceIdentifier = id;
            context.Response.Headers[Header] = id;

            var logger = context.RequestServices.GetRequiredService<ILoggerFactory>().CreateLogger("Api.RequestId");
            using (logger.BeginScope(new Dictionary<string, object> { ["RequestId"] = id }))
            {
                await next(context);
            }
        });
}
