package com.luixtech.auth.repository;

import com.luixtech.auth.domain.Application;
import com.luixtech.auth.enums.ApplicationType;
import com.luixtech.auth.jooq.tables.records.ApplicationRecord;
import lombok.RequiredArgsConstructor;
import org.jooq.DSLContext;
import org.springframework.stereotype.Repository;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import static com.luixtech.auth.jooq.Tables.APPLICATION;
import static com.luixtech.auth.repository.JooqSupport.ensureId;
import static com.luixtech.auth.repository.JooqSupport.toInstant;
import static com.luixtech.auth.repository.JooqSupport.toOffsetDateTime;

@Repository
@RequiredArgsConstructor
public class ApplicationRepository {

    private final DSLContext dsl;

    public List<Application> findAll() {
        return dsl.selectFrom(APPLICATION)
                .orderBy(APPLICATION.CREATED_AT.desc(), APPLICATION.ID.desc())
                .fetch(this::toDomain);
    }

    public List<Application> findEnabledByType(ApplicationType type) {
        return dsl.selectFrom(APPLICATION)
                .where(APPLICATION.TYPE.eq(type.name()))
                .and(APPLICATION.ENABLED.isTrue())
                .fetch(this::toDomain);
    }

    public Optional<Application> findById(String id) {
        return dsl.selectFrom(APPLICATION)
                .where(APPLICATION.ID.eq(id))
                .fetchOptional(this::toDomain);
    }

    public Optional<Application> findEnabledByClientId(String clientId) {
        return dsl.selectFrom(APPLICATION)
                .where(APPLICATION.CLIENT_ID.eq(clientId))
                .and(APPLICATION.ENABLED.isTrue())
                .fetchOptional(this::toDomain);
    }

    public Application save(Application application) {
        Instant now = Instant.now();
        application.setId(ensureId(application.getId()));
        if (application.getCreatedAt() == null) {
            application.setCreatedAt(now);
        }
        application.setUpdatedAt(now);
        ApplicationRecord r = toRecord(application);
        dsl.insertInto(APPLICATION)
                .set(r)
                .onConflict(APPLICATION.ID)
                .doUpdate()
                .set(r)
                .execute();
        return application;
    }

    public void deleteById(String id) {
        dsl.deleteFrom(APPLICATION)
                .where(APPLICATION.ID.eq(id))
                .execute();
    }

    private ApplicationRecord toRecord(Application application) {
        ApplicationRecord r = new ApplicationRecord();
        r.setId(application.getId());
        r.setClientId(application.getClientId());
        r.setClientSecretHash(application.getClientSecretHash());
        r.setName(application.getName());
        r.setDescription(application.getDescription());
        r.setType(application.getType().name());
        r.setRedirectUris(application.getRedirectUris().toArray(String[]::new));
        r.setPostLogoutRedirectUris(application.getPostLogoutRedirectUris().toArray(String[]::new));
        r.setApiResources(application.getApiResources().toArray(String[]::new));
        r.setEnabled(application.isEnabled());
        r.setCreatedAt(toOffsetDateTime(application.getCreatedAt()));
        r.setUpdatedAt(toOffsetDateTime(application.getUpdatedAt()));
        return r;
    }

    private Application toDomain(ApplicationRecord r) {
        return Application.builder()
                .id(r.getId())
                .clientId(r.getClientId())
                .clientSecretHash(r.getClientSecretHash())
                .name(r.getName())
                .description(r.getDescription())
                .type(ApplicationType.valueOf(r.getType()))
                .redirectUris(List.of(r.getRedirectUris()))
                .postLogoutRedirectUris(List.of(r.getPostLogoutRedirectUris()))
                .apiResources(List.of(r.getApiResources()))
                .enabled(r.getEnabled())
                .createdAt(toInstant(r.getCreatedAt()))
                .updatedAt(toInstant(r.getUpdatedAt()))
                .build();
    }
}
