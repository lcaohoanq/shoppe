package com.lcaohoanq.common.quota;

import java.time.Duration;
import java.time.LocalDateTime;
import org.junit.jupiter.api.Test;
import static org.junit.jupiter.api.Assertions.*;

class QuotaWindowTest {
    private final LocalDateTime now = LocalDateTime.of(2026, 1, 1, 12, 0);
    private final Duration hour = Duration.ofHours(1);

    @Test
    void countsOnceAndKeepsOriginalDeadline() {
        var window = new QuotaWindow(0, now.plusMinutes(5));
        var next = window.consume(1, hour, now).orElseThrow();
        assertEquals(new QuotaWindow(1, window.resetsAt()), next);
        assertTrue(next.consume(1, hour, now).isEmpty());
    }

    @Test
    void resetsAtBoundaryWithFullDurationPrecision() {
        var window = new QuotaWindow(10, now);
        var next = window.consume(10, Duration.ofMillis(250), now).orElseThrow();
        assertEquals(new QuotaWindow(1, now.plusNanos(250_000_000)), next);
        assertTrue(window.consume(0, hour, now).isEmpty());
    }
}
