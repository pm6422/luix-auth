package com.luixtech.auth.repository;

import lombok.RequiredArgsConstructor;
import org.jooq.DSLContext;
import org.springframework.security.oauth2.core.AuthorizationGrantType;
import org.springframework.stereotype.Repository;

import java.time.Duration;
import java.time.Instant;
import java.time.OffsetDateTime;

import static com.luixtech.auth.jooq.Tables.OAUTH2_AUTHORIZATION;
import static com.luixtech.auth.repository.JooqSupport.toOffsetDateTime;
import static org.jooq.impl.DSL.greatest;

/** Removes issued tokens. Spring Authorization Server reads and writes the table itself. */
@Repository
@RequiredArgsConstructor
public class AuthorizationRepository {

    private final DSLContext dsl;

    public void deleteByUserId(String userId) {
        dsl.deleteFrom(OAUTH2_AUTHORIZATION)
                .where(OAUTH2_AUTHORIZATION.PRINCIPAL_NAME.eq(userId))
                .execute();
    }

    public void deleteByApplicationId(String applicationId) {
        dsl.deleteFrom(OAUTH2_AUTHORIZATION)
                .where(OAUTH2_AUTHORIZATION.REGISTERED_CLIENT_ID.eq(applicationId))
                .execute();
    }

    /**
     * @param keepSignedIn how long the row of an expired user token is kept, because applications send the ID token
     *                     to sign out as long as their own session lasts
     */
    public int deleteExpired(Duration keepSignedIn) {
        OffsetDateTime now = toOffsetDateTime(Instant.now());
        return dsl.deleteFrom(OAUTH2_AUTHORIZATION)
                .where(greatest(
                        OAUTH2_AUTHORIZATION.AUTHORIZATION_CODE_EXPIRES_AT,
                        OAUTH2_AUTHORIZATION.ACCESS_TOKEN_EXPIRES_AT,
                        OAUTH2_AUTHORIZATION.REFRESH_TOKEN_EXPIRES_AT).lt(now.minus(keepSignedIn)))
                .or(OAUTH2_AUTHORIZATION.AUTHORIZATION_GRANT_TYPE.eq(AuthorizationGrantType.CLIENT_CREDENTIALS.getValue())
                        .and(OAUTH2_AUTHORIZATION.ACCESS_TOKEN_EXPIRES_AT.lt(now)))
                .execute();
    }
}
