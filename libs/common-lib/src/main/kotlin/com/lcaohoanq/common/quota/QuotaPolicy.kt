package com.lcaohoanq.common.quota

import com.lcaohoanq.common.annotations.DynamicApiQuotable
import com.lcaohoanq.common.enums.UserEnum.Role
import java.time.Duration

data class QuotaPolicy(val limit: Int, val duration: Duration = Duration.ofHours(1)) {
    companion object {
        fun forRole(role: Role) = when (role) {
            Role.MEMBER -> QuotaPolicy(10)
            Role.STAFF -> QuotaPolicy(20)
            Role.ADMIN -> QuotaPolicy(50, Duration.ofDays(1))
        }

        // Per-endpoint overrides have always used an hourly window for all roles.
        fun forEndpoint(role: Role, rule: DynamicApiQuotable) = QuotaPolicy(
            when (role) {
                Role.MEMBER -> rule.memberMaxRequests
                Role.STAFF -> rule.staffMaxRequests
                Role.ADMIN -> rule.adminMaxRequests
            }
        )
    }
}
