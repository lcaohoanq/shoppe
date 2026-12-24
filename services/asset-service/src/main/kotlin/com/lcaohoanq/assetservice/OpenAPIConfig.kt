package com.lcaohoanq.assetservice

import com.lcaohoanq.openapi.ServiceDocs
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration

@Configuration
class OpenAPIConfig {
    @Bean
    fun customOpenAPI() = ServiceDocs.create("Asset API Services", "JavaInUseSecurityScheme", true)

    @Bean
    fun publicApi() = ServiceDocs.publicApi()
}
