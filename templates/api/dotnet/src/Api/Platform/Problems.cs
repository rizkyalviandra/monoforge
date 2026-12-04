using Microsoft.AspNetCore.WebUtilities;

namespace Api.Platform;

/// <summary>Turns empty error responses (unknown route, wrong method) into RFC 9457 <c>application/problem+json</c>.</summary>
public static class Problems
{
    public static IApplicationBuilder UseProblemStatusPages(this IApplicationBuilder app) =>
        app.UseStatusCodePages(context =>
        {
            var status = context.HttpContext.Response.StatusCode;
            var title = status switch
            {
                StatusCodes.Status404NotFound => "Not found",
                StatusCodes.Status405MethodNotAllowed => "Method not allowed",
                _ => ReasonPhrases.GetReasonPhrase(status),
            };
            return Results.Problem(statusCode: status, title: title, type: "about:blank").ExecuteAsync(context.HttpContext);
        });
}
