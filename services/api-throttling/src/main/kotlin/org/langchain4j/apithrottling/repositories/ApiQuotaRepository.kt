package org.langchain4j.apithrottling.repositories

import org.langchain4j.apithrottling.entities.ApiQuota
import jakarta.persistence.LockModeType
import org.springframework.data.jpa.repository.Lock
import org.springframework.data.jpa.repository.JpaRepository
import java.util.*

interface ApiQuotaRepository : JpaRepository<ApiQuota, Long> {
    @Lock(LockModeType.PESSIMISTIC_WRITE)
    fun findByUserIdAndApiEndpoint(userId: Long, apiEndpoint: String): Optional<ApiQuota>
    fun findByUserId(userId: Long): List<ApiQuota>?
}
