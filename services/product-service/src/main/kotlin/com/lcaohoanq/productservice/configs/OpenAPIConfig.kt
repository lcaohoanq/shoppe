package com.lcaohoanq.productservice.configs

import com.lcaohoanq.openapi.ServiceDocs
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration

@Configuration
class OpenAPIConfig {
    @Bean
    fun customOpenAPI() = ServiceDocs.create("Product API Services", "JavaInUseSecurityScheme", true)

    @Bean
    fun publicApi() = ServiceDocs.publicApi()
}
