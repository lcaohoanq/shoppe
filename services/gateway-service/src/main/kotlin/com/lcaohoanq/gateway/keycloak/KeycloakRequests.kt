package com.lcaohoanq.gateway.keycloak

import com.fasterxml.jackson.annotation.JsonProperty
import jakarta.validation.constraints.NotBlank

data class LoginRequest(
    @field:NotBlank(message = "Username is required")
    val username: String,

    @field:NotBlank(message = "Password is required")
    val password: String
)

data class TokenResponse(
    @JsonProperty("access_token") val accessToken: String,
    @JsonProperty("expires_in") val expiresIn: Long,
    @JsonProperty("refresh_token") val refreshToken: String,
    @JsonProperty("refresh_expires_in") val refreshExpiresIn: Long,
    @JsonProperty("token_type") val tokenType: String
)

data class RefreshTokenRequest(
    @field:NotBlank(message = "Refresh token is required")
    @JsonProperty("refresh_token") val refreshToken: String
)

data class LogoutRequest(
    @field:NotBlank(message = "Refresh token is required")
    @JsonProperty("refresh_token") val refreshToken: String
)

data class UserRegistrationRequest(
    @field:NotBlank(message = "Username is required")
    val username: String,

    @field:NotBlank(message = "Email is required")
    val email: String,

    @field:NotBlank(message = "Password is required")
    val password: String,

    val firstName: String?,
    val lastName: String?,
    val attributes: Map<String, List<String>>? = null
)

data class UserUpdateRequest(
    val firstName: String?,
    val lastName: String?,
    val email: String?,
    val attributes: Map<String, List<String>>? = null
)

data class ResetPasswordRequest(
    @field:NotBlank(message = "Email is required")
    val email: String
)

data class ChangePasswordRequest(
    @field:NotBlank(message = "Current password is required")
    val currentPassword: String,

    @field:NotBlank(message = "New password is required")
    val newPassword: String
)
