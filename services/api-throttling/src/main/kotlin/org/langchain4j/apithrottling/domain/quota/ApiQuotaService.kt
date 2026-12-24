package org.langchain4j.apithrottling.domain.quota

import com.lcaohoanq.common.metadata.QuotaMeta
import com.lcaohoanq.common.dto.QuotaPort
import org.langchain4j.apithrottling.entities.ApiQuota
import org.langchain4j.apithrottling.repositories.ApiQuotaRepository
import com.lcaohoanq.common.exceptions.TooManyRequestsException
import com.lcaohoanq.common.quota.QuotaPolicy
import com.lcaohoanq.common.quota.QuotaWindow
import org.springframework.stereotype.Service
import org.springframework.transaction.annotation.Transactional
import java.time.LocalDateTime

@Service
class ApiQuotaService(private val repository: ApiQuotaRepository) {
    fun findQuotasByUserId(id: Long) = repository.findByUserId(id)

    fun findAllQuotas() = repository.findAll().map {
        QuotaPort.QuotaResponse(
            it.userId,
            listOf(QuotaMeta(it.apiEndpoint, it.requestCount, it.maxRequests, it.resetTime))
        )
    }

    @Transactional
    fun consume(userId: Long, endpoint: String, policy: QuotaPolicy) {
        val quota = repository.findByUserIdAndApiEndpoint(userId, endpoint).orElse(null)
        val now = LocalDateTime.now()
        val window = quota?.let { QuotaWindow(it.requestCount, it.resetTime) } ?: QuotaWindow(0, now)
        val next = window.consume(quota?.maxRequests ?: policy.limit, policy.duration, now)
            .orElseThrow { TooManyRequestsException("Too many requests. Please try again later.") }
        val row = quota ?: ApiQuota(
            userId = userId, apiEndpoint = endpoint, maxRequests = policy.limit, resetTime = next.resetsAt()
        )
        row.requestCount = next.count()
        row.resetTime = next.resetsAt()
        repository.save(row)
    }
}
