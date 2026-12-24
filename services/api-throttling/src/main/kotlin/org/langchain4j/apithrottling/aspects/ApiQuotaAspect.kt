package org.langchain4j.apithrottling.aspects

import com.lcaohoanq.common.annotations.ApiQuotable
import com.lcaohoanq.common.annotations.DynamicApiQuotable
import com.lcaohoanq.commonspring.utils.unwrap
import com.lcaohoanq.common.quota.QuotaPolicy
import org.aspectj.lang.annotation.Aspect
import org.aspectj.lang.annotation.Before
import org.langchain4j.apithrottling.clients.AuthFeignClient
import org.langchain4j.apithrottling.domain.quota.ApiQuotaService
import org.springframework.stereotype.Component

@Aspect
@Component
class ApiQuotaAspect(
    private val apiQuotaService: ApiQuotaService,
    private val authFeignClient: AuthFeignClient
) {
    @Before("@annotation(rule)")
    fun checkApiQuota(rule: ApiQuotable) {
        val user = unwrap(authFeignClient.getCurrentAuthenticatedUser())
        apiQuotaService.consume(requireNotNull(user.id), rule.endpoint, QuotaPolicy.forRole(requireNotNull(user.role)))
    }

    @Before("@annotation(rule)")
    fun checkDynamicApiQuota(rule: DynamicApiQuotable) {
        val user = unwrap(authFeignClient.getCurrentAuthenticatedUser())
        val policy = QuotaPolicy.forEndpoint(requireNotNull(user.role), rule)
        apiQuotaService.consume(requireNotNull(user.id), rule.endpoint, policy)
    }
}
