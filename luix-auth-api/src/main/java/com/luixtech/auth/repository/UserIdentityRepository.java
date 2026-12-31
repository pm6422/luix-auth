package com.luixtech.auth.repository;

import com.luixtech.auth.enums.SocialProvider;
import lombok.RequiredArgsConstructor;
import org.jooq.DSLContext;
import org.springframework.stereotype.Repository;

import java.util.Optional;

import static com.luixtech.auth.jooq.Tables.USER_IDENTITY;
import static com.luixtech.auth.repository.JooqSupport.ensureId;

/** The Google and GitHub accounts that belong to a user. */
@Repository
@RequiredArgsConstructor
public class UserIdentityRepository {

    private final DSLContext dsl;

    public Optional<String> findUserId(SocialProvider provider, String subject) {
        return dsl.select(USER_IDENTITY.USER_ID)
                .from(USER_IDENTITY)
                .where(USER_IDENTITY.PROVIDER.eq(provider.getId()))
                .and(USER_IDENTITY.SUBJECT.eq(subject))
                .fetchOptional(USER_IDENTITY.USER_ID);
    }

    public void save(String userId, SocialProvider provider, String subject) {
        dsl.insertInto(USER_IDENTITY)
                .set(USER_IDENTITY.ID, ensureId(null))
                .set(USER_IDENTITY.USER_ID, userId)
                .set(USER_IDENTITY.PROVIDER, provider.getId())
                .set(USER_IDENTITY.SUBJECT, subject)
                .onConflictDoNothing()
                .execute();
    }

    public void deleteByUserId(String userId) {
        dsl.deleteFrom(USER_IDENTITY)
                .where(USER_IDENTITY.USER_ID.eq(userId))
                .execute();
    }
}
