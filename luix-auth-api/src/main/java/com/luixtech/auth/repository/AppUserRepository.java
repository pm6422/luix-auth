package com.luixtech.auth.repository;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.jooq.tables.records.AppUserRecord;
import lombok.RequiredArgsConstructor;
import org.jooq.DSLContext;
import org.springframework.stereotype.Repository;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import static com.luixtech.auth.jooq.Tables.APP_USER;
import static com.luixtech.auth.repository.JooqSupport.ensureId;
import static com.luixtech.auth.repository.JooqSupport.toInstant;
import static com.luixtech.auth.repository.JooqSupport.toOffsetDateTime;

@Repository
@RequiredArgsConstructor
public class AppUserRepository {

    private final DSLContext dsl;

    public List<AppUser> findAll() {
        return dsl.selectFrom(APP_USER)
                .orderBy(APP_USER.CREATED_AT.desc(), APP_USER.ID.desc())
                .fetch(this::toDomain);
    }

    public Optional<AppUser> findById(String id) {
        return dsl.selectFrom(APP_USER)
                .where(APP_USER.ID.eq(id))
                .fetchOptional(this::toDomain);
    }

    public Optional<AppUser> findByUsername(String username) {
        return dsl.selectFrom(APP_USER)
                .where(APP_USER.USERNAME.eq(username))
                .fetchOptional(this::toDomain);
    }

    public Optional<AppUser> findByEmail(String email) {
        return dsl.selectFrom(APP_USER)
                .where(APP_USER.EMAIL.eq(email))
                .fetchOptional(this::toDomain);
    }

    /** Locks the rows until the transaction ends, so that two admins cannot remove each other at the same time. */
    public long countActiveAdminsForUpdate() {
        return dsl.select(APP_USER.ID)
                .from(APP_USER)
                .where(APP_USER.ROLE.eq(AppUser.ROLE_ADMIN))
                .and(APP_USER.ENABLED.isTrue())
                .orderBy(APP_USER.ID)
                .forUpdate()
                .fetch()
                .size();
    }

    public AppUser save(AppUser user) {
        Instant now = Instant.now();
        user.setId(ensureId(user.getId()));
        if (user.getCreatedAt() == null) {
            user.setCreatedAt(now);
        }
        user.setUpdatedAt(now);
        AppUserRecord r = toRecord(user);
        dsl.insertInto(APP_USER)
                .set(r)
                .onConflict(APP_USER.ID)
                .doUpdate()
                .set(r)
                .execute();
        return user;
    }

    public void updateLastLoginAt(String id, Instant lastLoginAt) {
        dsl.update(APP_USER)
                .set(APP_USER.LAST_LOGIN_AT, toOffsetDateTime(lastLoginAt))
                .where(APP_USER.ID.eq(id))
                .execute();
    }

    public void updatePicture(String id, String picture) {
        dsl.update(APP_USER)
                .set(APP_USER.PICTURE, picture)
                .where(APP_USER.ID.eq(id))
                .execute();
    }

    public void deleteById(String id) {
        dsl.deleteFrom(APP_USER)
                .where(APP_USER.ID.eq(id))
                .execute();
    }

    private AppUserRecord toRecord(AppUser user) {
        AppUserRecord r = new AppUserRecord();
        r.setId(user.getId());
        r.setUsername(user.getUsername());
        r.setEmail(user.getEmail());
        r.setName(user.getName());
        r.setPicture(user.getPicture());
        r.setPasswordHash(user.getPasswordHash());
        r.setRole(user.getRole());
        r.setEnabled(user.isEnabled());
        r.setTimeZoneId(user.getTimeZoneId());
        r.setTimeFormatId(user.getTimeFormatId());
        r.setLastLoginAt(toOffsetDateTime(user.getLastLoginAt()));
        r.setCreatedAt(toOffsetDateTime(user.getCreatedAt()));
        r.setUpdatedAt(toOffsetDateTime(user.getUpdatedAt()));
        return r;
    }

    private AppUser toDomain(AppUserRecord r) {
        return AppUser.builder()
                .id(r.getId())
                .username(r.getUsername())
                .email(r.getEmail())
                .name(r.getName())
                .picture(r.getPicture())
                .passwordHash(r.getPasswordHash())
                .role(r.getRole())
                .enabled(r.getEnabled())
                .timeZoneId(r.getTimeZoneId())
                .timeFormatId(r.getTimeFormatId())
                .lastLoginAt(toInstant(r.getLastLoginAt()))
                .createdAt(toInstant(r.getCreatedAt()))
                .updatedAt(toInstant(r.getUpdatedAt()))
                .build();
    }
}
