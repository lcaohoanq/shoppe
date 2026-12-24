package com.lcaohoanq.gateway.config

import com.lcaohoanq.openapi.ServiceDocs
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration

@Configuration
class OpenAPIConfig {
    @Bean
    fun customOpenAPI() = ServiceDocs.create("Gateway Services", BEARER_KEY_SECURITY_SCHEME, false)

    companion object {
        const val BEARER_KEY_SECURITY_SCHEME = "bearer-key"
    }
}
