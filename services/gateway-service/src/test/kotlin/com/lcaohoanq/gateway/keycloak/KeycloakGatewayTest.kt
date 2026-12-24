package com.lcaohoanq.gateway.keycloak

import com.lcaohoanq.gateway.controller.KeycloakGatewayController
import com.lcaohoanq.gateway.service.TokenBlacklistService
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Test
import org.springframework.http.HttpHeaders
import org.springframework.http.HttpStatus
import org.springframework.web.reactive.function.client.ClientRequest
import org.springframework.web.reactive.function.client.ClientResponse
import org.springframework.web.reactive.function.client.WebClient
import reactor.core.publisher.Mono

class KeycloakGatewayTest {
    private val requests = mutableListOf<ClientRequest>()

    private fun gateway(vararg responses: ClientResponse): KeycloakGatewayController {
        val builder = WebClient.builder().exchangeFunction { request ->
            requests.add(request)
            Mono.just(responses[requests.lastIndex])
        }
        val url = "https://identity.example.test/"
        val sessions = KeycloakSessions(builder, url, "shop", "web", TokenBlacklistService())
        return KeycloakGatewayController(sessions, KeycloakUsers(builder, url, "shop", sessions))
    }

    private fun json(body: String) = ClientResponse.create(HttpStatus.OK)
        .header(HttpHeaders.CONTENT_TYPE, "application/json").body(body).build()

    @Test
    fun rejectedLoginReturnsUnauthorized() {
        val controller = gateway(ClientResponse.create(HttpStatus.BAD_REQUEST).build())
        val result = controller.getToken(LoginRequest("user", "invalid")).block()!!
        assertEquals(HttpStatus.UNAUTHORIZED, result.statusCode)
        assertEquals("/realms/shop/protocol/openid-connect/token", requests.single().url().path)
    }

    @Test
    fun missingUserDoesNotTriggerEmail() {
        val controller = gateway(json("[]"))
        val result = controller.resetPassword("Bearer example", ResetPasswordRequest("a+b@example.test")).block()!!
        assertEquals(HttpStatus.NOT_FOUND, result.statusCode)
        assertEquals("email=a%2Bb%40example.test", requests.single().url().rawQuery)
    }

    @Test
    fun passwordResetForwardsAuthorizationOnBothCalls() {
        val controller = gateway(json("""[{"id":"123"}]"""), ClientResponse.create(HttpStatus.NO_CONTENT).build())
        val result = controller.resetPassword("Bearer example", ResetPasswordRequest("user@example.test")).block()!!
        assertEquals(HttpStatus.OK, result.statusCode)
        assertEquals(listOf("/admin/realms/shop/users", "/admin/realms/shop/users/123/execute-actions-email"),
            requests.map { it.url().path })
        requests.forEach { assertEquals("Bearer example", it.headers().getFirst(HttpHeaders.AUTHORIZATION)) }
    }
}
