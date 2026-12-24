package com.lcaohoanq.authservice.configs

import com.lcaohoanq.openapi.ServiceDocs
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration

@Configuration
class OpenAPIConfig {
    @Bean
    fun customOpenAPI() = ServiceDocs.create("Auth API Services", BEARER_KEY_SECURITY_SCHEME, true)

    @Bean
    fun publicApi() = ServiceDocs.publicApi()

    companion object {
        const val BEARER_KEY_SECURITY_SCHEME = "bearer-key"
    }
}
