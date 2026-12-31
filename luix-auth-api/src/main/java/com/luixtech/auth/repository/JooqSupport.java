package com.luixtech.auth.repository;

import com.luixtech.boot.jooq.JooqTypeSupport;
import com.luixtech.core.id.TsidGenerator;

import java.time.Instant;
import java.time.OffsetDateTime;

final class JooqSupport {

    private JooqSupport() {
    }

    static String ensureId(String currentId) {
        return TsidGenerator.ensureId(currentId);
    }

    static OffsetDateTime toOffsetDateTime(Instant instant) {
        return JooqTypeSupport.toOffsetDateTime(instant);
    }

    static Instant toInstant(OffsetDateTime odt) {
        return JooqTypeSupport.toInstant(odt);
    }
}
