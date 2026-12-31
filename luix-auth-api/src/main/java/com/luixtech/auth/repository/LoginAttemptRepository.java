package com.luixtech.auth.repository;

import lombok.RequiredArgsConstructor;
import org.jooq.Condition;
import org.jooq.DSLContext;
import org.springframework.stereotype.Repository;

import java.time.Duration;
import java.time.Instant;
import java.time.OffsetDateTime;

import static com.luixtech.auth.jooq.Tables.LOGIN_ATTEMPT;
import static com.luixtech.auth.repository.JooqSupport.toOffsetDateTime;
import static org.jooq.impl.DSL.when;

@Repository
@RequiredArgsConstructor
public class LoginAttemptRepository {

    private final DSLContext dsl;

    /**
     * Counts an attempt before the password is checked, so that parallel requests cannot get around the limit.
     *
     * @return whether the attempt is allowed. The time stays the same once the limit is reached, so it ends
     * after the window even if somebody keeps trying.
     */
    public boolean tryAttempt(String key, int maxAttempts, Duration window) {
        OffsetDateTime now = toOffsetDateTime(Instant.now());
        Condition expired = LOGIN_ATTEMPT.LAST_ATTEMPT_AT.lt(now.minus(window));
        Integer count = dsl.insertInto(LOGIN_ATTEMPT)
                .set(LOGIN_ATTEMPT.LOGIN_KEY, key)
                .set(LOGIN_ATTEMPT.ATTEMPT_COUNT, 1)
                .set(LOGIN_ATTEMPT.LAST_ATTEMPT_AT, now)
                .onConflict(LOGIN_ATTEMPT.LOGIN_KEY)
                .doUpdate()
                .set(LOGIN_ATTEMPT.ATTEMPT_COUNT, when(expired, 1)
                        .when(LOGIN_ATTEMPT.ATTEMPT_COUNT.gt(maxAttempts), LOGIN_ATTEMPT.ATTEMPT_COUNT)
                        .otherwise(LOGIN_ATTEMPT.ATTEMPT_COUNT.plus(1)))
                .set(LOGIN_ATTEMPT.LAST_ATTEMPT_AT, when(expired.or(LOGIN_ATTEMPT.ATTEMPT_COUNT.lt(maxAttempts)), now)
                        .otherwise(LOGIN_ATTEMPT.LAST_ATTEMPT_AT))
                .returningResult(LOGIN_ATTEMPT.ATTEMPT_COUNT)
                .fetchSingle(LOGIN_ATTEMPT.ATTEMPT_COUNT);
        return count <= maxAttempts;
    }

    public void deleteByKey(String key) {
        dsl.deleteFrom(LOGIN_ATTEMPT)
                .where(LOGIN_ATTEMPT.LOGIN_KEY.eq(key))
                .execute();
    }

    public int deleteOlderThan(Instant time) {
        return dsl.deleteFrom(LOGIN_ATTEMPT)
                .where(LOGIN_ATTEMPT.LAST_ATTEMPT_AT.lt(toOffsetDateTime(time)))
                .execute();
    }
}
