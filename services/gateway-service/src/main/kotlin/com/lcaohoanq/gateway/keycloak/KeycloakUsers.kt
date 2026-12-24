package com.lcaohoanq.gateway.keycloak

import com.lcaohoanq.common.dto.UserPort
import org.springframework.beans.factory.annotation.Value
import org.springframework.http.HttpHeaders.AUTHORIZATION
import org.springframework.http.MediaType.APPLICATION_JSON
import org.springframework.stereotype.Service
import org.springframework.web.reactive.function.client.WebClient
import reactor.core.publisher.Mono

@Service
class KeycloakUsers(
    builder: WebClient.Builder,
    @Value("\${keycloak.url}") url: String,
    @Value("\${keycloak.realm}") realm: String,
    private val sessions: KeycloakSessions
) {
    private val admin = builder.clone().baseUrl("${url.trimEnd('/')}/admin/realms/$realm").build()

    private fun password(value: String) = mapOf("type" to "password", "value" to value, "temporary" to false)

    private fun WebClient.RequestBodySpec.send(header: String, payload: Any): Mono<Void> =
        this.header(AUTHORIZATION, header).contentType(APPLICATION_JSON).bodyValue(payload)
            .retrieve().toBodilessEntity().then()

    fun register(header: String, request: UserRegistrationRequest): Mono<Void> =
        admin.post().uri("/users").send(header, mapOf(
            "username" to request.username,
            "email" to request.email,
            "enabled" to true,
            "credentials" to listOf(password(request.password)),
            "firstName" to request.firstName.orEmpty(),
            "lastName" to request.lastName.orEmpty(),
            "attributes" to request.attributes.orEmpty()
        ))

    fun get(header: String, id: String): Mono<UserPort.UserResponse> =
        admin.get().uri("/users/{id}", id).header(AUTHORIZATION, header)
            .retrieve().bodyToMono(UserPort.UserResponse::class.java)

    fun update(header: String, id: String, request: UserUpdateRequest): Mono<Void> {
        val updates = buildMap<String, Any> {
            request.firstName?.let { put("firstName", it) }
            request.lastName?.let { put("lastName", it) }
            request.email?.let { put("email", it) }
            request.attributes?.let { put("attributes", it) }
        }
        return admin.put().uri("/users/{id}", id).send(header, updates)
    }

    fun delete(header: String, id: String): Mono<Void> =
        admin.delete().uri("/users/{id}", id).header(AUTHORIZATION, header)
            .retrieve().toBodilessEntity().then()

    fun sendResetEmail(header: String, email: String): Mono<Boolean> =
        admin.get().uri("/users?email={email}", email).header(AUTHORIZATION, header)
            .retrieve().bodyToFlux(Map::class.java).next()
            .flatMap { user ->
                admin.put().uri("/users/{id}/execute-actions-email", user["id"] as String)
                    .send(header, listOf("UPDATE_PASSWORD")).thenReturn(true)
            }.defaultIfEmpty(false)

    fun changePassword(header: String, newPassword: String): Mono<Void> =
        sessions.subject(header).flatMap { id ->
            admin.put().uri("/users/{id}/reset-password", id).send(header, password(newPassword))
        }

    fun assignRole(header: String, id: String, name: String): Mono<Void> =
        admin.get().uri("/roles/{name}", name).header(AUTHORIZATION, header)
            .retrieve().bodyToMono(Map::class.java).flatMap { role ->
                admin.post().uri("/users/{id}/role-mappings/realm", id).send(header, listOf(role))
            }

    fun roles(header: String, id: String): Mono<List<*>> =
        admin.get().uri("/users/{id}/role-mappings/realm", id).header(AUTHORIZATION, header)
            .retrieve().bodyToMono(List::class.java)
}
