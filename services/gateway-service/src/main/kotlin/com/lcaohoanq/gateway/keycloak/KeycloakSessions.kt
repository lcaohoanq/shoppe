package com.lcaohoanq.gateway.keycloak

import com.lcaohoanq.common.dto.UserPort
import com.lcaohoanq.gateway.service.TokenBlacklistService
import org.springframework.beans.factory.annotation.Value
import org.springframework.http.HttpHeaders.AUTHORIZATION
import org.springframework.security.oauth2.jwt.NimbusReactiveJwtDecoder
import org.springframework.stereotype.Service
import org.springframework.web.reactive.function.BodyInserters
import org.springframework.web.reactive.function.client.WebClient
import reactor.core.publisher.Mono

@Service
class KeycloakSessions(
    builder: WebClient.Builder,
    @Value("\${keycloak.url}") url: String,
    @Value("\${keycloak.realm}") realm: String,
    @Value("\${keycloak.client-id}") private val clientId: String,
    private val blacklist: TokenBlacklistService
) {
    private val issuer = "${url.trimEnd('/')}/realms/$realm/protocol/openid-connect"
    private val client = builder.clone().baseUrl(issuer).build()
    private val decoder = NimbusReactiveJwtDecoder.withJwkSetUri("$issuer/certs").build()

    fun login(request: LoginRequest): Mono<TokenResponse> =
        client.post().uri("/token")
            .body(BodyInserters.fromFormData("client_id", clientId)
                .with("grant_type", "password")
                .with("username", request.username)
                .with("password", request.password))
            .retrieve().bodyToMono(TokenResponse::class.java)

    fun logout(header: String, refreshToken: String): Mono<Void> {
        if (!header.startsWith("Bearer ", ignoreCase = true)) {
            return Mono.error(IllegalArgumentException("Bearer token required"))
        }
        val token = header.substring(7)
        return decoder.decode(token).flatMap { jwt ->
            jwt.expiresAt?.let { blacklist.blacklistToken(token, it) }
            client.post().uri("/logout")
                .body(BodyInserters.fromFormData("client_id", clientId).with("refresh_token", refreshToken))
                .retrieve().toBodilessEntity().then()
        }
    }

    private fun userInfo(header: String) =
        client.get().uri("/userinfo").header(AUTHORIZATION, header).retrieve()

    fun currentUser(header: String): Mono<UserPort.UserResponse> =
        userInfo(header).bodyToMono(UserPort.UserResponse::class.java)

    fun subject(header: String): Mono<String> =
        userInfo(header).bodyToMono(Map::class.java).map { it["sub"] as String }
}
