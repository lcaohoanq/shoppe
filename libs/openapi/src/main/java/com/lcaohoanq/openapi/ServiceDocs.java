package com.lcaohoanq.openapi;

import io.swagger.v3.oas.models.Components;
import io.swagger.v3.oas.models.ExternalDocumentation;
import io.swagger.v3.oas.models.OpenAPI;
import io.swagger.v3.oas.models.info.Contact;
import io.swagger.v3.oas.models.info.Info;
import io.swagger.v3.oas.models.info.License;
import io.swagger.v3.oas.models.media.BooleanSchema;
import io.swagger.v3.oas.models.media.IntegerSchema;
import io.swagger.v3.oas.models.media.ObjectSchema;
import io.swagger.v3.oas.models.media.StringSchema;
import io.swagger.v3.oas.models.security.SecurityRequirement;
import io.swagger.v3.oas.models.security.SecurityScheme;
import io.swagger.v3.oas.models.servers.Server;
import org.springdoc.core.models.GroupedOpenApi;

public final class ServiceDocs {
    private ServiceDocs() {}

    public static OpenAPI create(String title, String scheme, boolean includeResponses) {
        var components = new Components().addSecuritySchemes(scheme, new SecurityScheme()
                .name(scheme.equals("bearer-key") ? "BEARER_KEY_SECURITY_SCHEME" : scheme)
                .type(SecurityScheme.Type.HTTP).scheme("bearer").bearerFormat("JWT")
                .description("Please enter JWT token"));
        if (includeResponses) {
            components.addSchemas("ApiResponse", new ObjectSchema()
                    .description("Standard API response wrapper")
                    .addProperty("message", new StringSchema().example("Operation successful"))
                    .addProperty("reason", new StringSchema().example("The operation completed successfully"))
                    .addProperty("statusCode", new IntegerSchema().example(200))
                    .addProperty("isSuccess", new BooleanSchema().example(true))
                    .addProperty("data", new ObjectSchema().description("Response payload - varies by endpoint")));
            components.addSchemas("ApiErrorResponse", new ObjectSchema()
                    .description("Error response wrapper")
                    .addProperty("message", new StringSchema().example("Error message"))
                    .addProperty("reason", new StringSchema().example("Detailed error reason"))
                    .addProperty("status_code", new IntegerSchema().example(400))
                    .addProperty("is_success", new BooleanSchema().example(false)));
        }
        return new OpenAPI()
                .info(new Info().title(title).version("1.0.0")
                        .description("REST API documentation for My services")
                        .contact(new Contact().name("Your Team Name").email("team@example.com"))
                        .license(new License().name("Private License")))
                .externalDocs(new ExternalDocumentation().description("API Documentation").url("https://your-docs-url.com"))
                .addSecurityItem(new SecurityRequirement().addList(scheme))
                .components(components)
                .addServersItem(new Server().url("/").description("Local server"));
    }

    public static GroupedOpenApi publicApi() {
        return GroupedOpenApi.builder().group("public").pathsToMatch("/**").build();
    }
}
