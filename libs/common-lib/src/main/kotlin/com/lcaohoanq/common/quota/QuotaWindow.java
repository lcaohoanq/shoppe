package com.lcaohoanq.common.quota;

import java.time.Duration;
import java.time.LocalDateTime;
import java.util.Optional;

/** Immutable fixed window. The repository persists a new state only for accepted requests. */
public record QuotaWindow(int count, LocalDateTime resetsAt) {
    public Optional<QuotaWindow> consume(int limit, Duration duration, LocalDateTime now) {
        boolean expired = !now.isBefore(resetsAt);
        int used = expired ? 0 : count;
        if (used >= limit) return Optional.empty();
        return Optional.of(new QuotaWindow(used + 1, expired ? now.plus(duration) : resetsAt));
    }
}
