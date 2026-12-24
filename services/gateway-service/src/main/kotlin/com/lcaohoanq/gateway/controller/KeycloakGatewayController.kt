package com.lcaohoanq.gateway.controller

import com.lcaohoanq.common.dto.UserPort
import com.lcaohoanq.gateway.keycloak.*
import io.swagger.v3.oas.annotations.Operation
import io.swagger.v3.oas.annotations.tags.Tag
import org.springframework.http.MediaType
import org.springframework.http.ResponseEntity
import org.springframework.validation.annotation.Validated
import org.springframework.web.bind.annotation.*
import reactor.core.publisher.Mono

@Tag(name = "Keycloak", description = "Keycloak API")
@RestController
@RequestMapping("/keycloak")
class KeycloakGatewayController(
    private val sessions: KeycloakSessions,
    private val users: KeycloakUsers
) {
    @PostMapping("/token", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun getToken(
        @Validated @RequestBody request: LoginRequest
    ): Mono<ResponseEntity<TokenResponse>> =
        sessions.login(request).response(401)

    @Operation(
        summary = "Logout user",
        description = "Invalidate the user's session and tokens"
    )
    @PostMapping("/logout", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun logout(
        @RequestHeader("Authorization") authHeader: String,
        @Validated @RequestBody request: LogoutRequest
    ): Mono<ResponseEntity<Void>> =
        sessions.logout(authHeader, request.refreshToken).acknowledge()

    @Operation(
        summary = "Register new user",
        description = "Create a new user in Keycloak"
    )
    @PostMapping("/users", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun registerUser(
        @RequestHeader("Authorization") authHeader: String,
        @Validated @RequestBody request: UserRegistrationRequest
    ): Mono<ResponseEntity<Void>> =
        users.register(authHeader, request).acknowledge(success = 201)

    @Operation(
        summary = "Get user details",
        description = "Get details of a user by ID"
    )
    @GetMapping("/users/{userId}")
    fun getUser(
        @RequestHeader("Authorization") authHeader: String,
        @PathVariable userId: String
    ): Mono<ResponseEntity<UserPort.UserResponse>> =
        users.get(authHeader, userId).response(404)

    @Operation(
        summary = "Update user details",
        description = "Update an existing user's details"
    )
    @PutMapping("/users/{userId}", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun updateUser(
        @RequestHeader("Authorization") authHeader: String,
        @PathVariable userId: String,
        @Validated @RequestBody request: UserUpdateRequest
    ): Mono<ResponseEntity<Void>> =
        users.update(authHeader, userId, request).acknowledge()

    @Operation(
        summary = "Delete user",
        description = "Delete a user by ID"
    )
    @DeleteMapping("/users/{userId}")
    fun deleteUser(
        @RequestHeader("Authorization") authHeader: String,
        @PathVariable userId: String
    ): Mono<ResponseEntity<Void>> =
        users.delete(authHeader, userId).acknowledge(failure = 404)

    @Operation(
        summary = "Reset password",
        description = "Send password reset email to the user"
    )
    @PostMapping("/users/reset-password", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun resetPassword(
        @RequestHeader("Authorization") authHeader: String,
        @Validated @RequestBody request: ResetPasswordRequest
    ): Mono<ResponseEntity<Void>> =
        users.sendResetEmail(authHeader, request.email)
            .map { ResponseEntity.status(if (it) 200 else 404).build<Void>() }
            .onErrorReturn(ResponseEntity.badRequest().build<Void>())

    @Operation(
        summary = "Change password",
        description = "Change the password for the authenticated user"
    )
    @PostMapping("/users/change-password", consumes = [MediaType.APPLICATION_JSON_VALUE])
    fun changePassword(
        @RequestHeader("Authorization") authHeader: String,
        @Validated @RequestBody request: ChangePasswordRequest
    ): Mono<ResponseEntity<Void>> =
        users.changePassword(authHeader, request.newPassword).acknowledge()

    @Operation(
        summary = "Get current user info",
        description = "Get information about the currently authenticated user"
    )
    @GetMapping("/users/me")
    fun getCurrentUser(
        @RequestHeader("Authorization") authHeader: String
    ): Mono<ResponseEntity<UserPort.UserResponse>> =
        sessions.currentUser(authHeader).response(401)

    @Operation(
        summary = "Assign role to user",
        description = "Assign a role to a specific user"
    )
    @PostMapping("/users/{userId}/roles/{roleName}")
    fun assignRoleToUser(
        @RequestHeader("Authorization") authHeader: String,
        @PathVariable userId: String,
        @PathVariable roleName: String
    ): Mono<ResponseEntity<Void>> =
        users.assignRole(authHeader, userId, roleName).acknowledge()

    @Operation(
        summary = "Get user roles",
        description = "Get all roles assigned to a user"
    )
    @GetMapping("/users/{userId}/roles")
    fun getUserRoles(
        @RequestHeader("Authorization") authHeader: String,
        @PathVariable userId: String
    ): Mono<ResponseEntity<List<*>>> =
        users.roles(authHeader, userId).response(404)

    @GetMapping("/test-member")
    fun testM(): ResponseEntity<String> {
        return ResponseEntity.ok("Keycloak Gateway member is working!")
    }

    @GetMapping("/test-admin")
    fun testA(): ResponseEntity<String> {
        return ResponseEntity.ok("Keycloak Gateway admin is working!")
    }

    private fun <T : Any> Mono<T>.response(failure: Int): Mono<ResponseEntity<T>> =
        map { ResponseEntity.ok(it) }.onErrorReturn(ResponseEntity.status(failure).build<T>())

    private fun Mono<Void>.acknowledge(success: Int = 200, failure: Int = 400): Mono<ResponseEntity<Void>> =
        thenReturn(ResponseEntity.status(success).build<Void>())
            .onErrorReturn(ResponseEntity.status(failure).build<Void>())
}
