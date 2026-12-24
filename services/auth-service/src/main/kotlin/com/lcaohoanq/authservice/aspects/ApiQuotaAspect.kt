package com.lcaohoanq.authservice.aspects

import com.lcaohoanq.authservice.domains.auth.IAuthService
import com.lcaohoanq.authservice.domains.quota.ApiQuotaService
import com.lcaohoanq.common.annotations.ApiQuotable
import com.lcaohoanq.common.annotations.DynamicApiQuotable
import com.lcaohoanq.common.quota.QuotaPolicy
import org.aspectj.lang.annotation.Aspect
import org.aspectj.lang.annotation.Before
import org.springframework.stereotype.Component

@Aspect
@Component
class ApiQuotaAspect(
    private val apiQuotaService: ApiQuotaService,
    private val authService: IAuthService
) {
    @Before("@annotation(rule)")
    fun checkApiQuota(rule: ApiQuotable) {
        val user = authService.getCurrentAuthenticatedUser()
        apiQuotaService.consume(requireNotNull(user.id), rule.endpoint, QuotaPolicy.forRole(requireNotNull(user.role)))
    }

    @Before("@annotation(rule)")
    fun checkDynamicApiQuota(rule: DynamicApiQuotable) {
        val user = authService.getCurrentAuthenticatedUser()
        val policy = QuotaPolicy.forEndpoint(requireNotNull(user.role), rule)
        apiQuotaService.consume(requireNotNull(user.id), rule.endpoint, policy)
    }
}
