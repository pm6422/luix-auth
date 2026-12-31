package com.luixtech.auth.repository;

import lombok.RequiredArgsConstructor;
import org.jooq.DSLContext;
import org.springframework.stereotype.Repository;

import java.util.Optional;

import static com.luixtech.auth.jooq.Tables.SIGNING_KEY;

/** Holds the encrypted keys. */
@Repository
@RequiredArgsConstructor
public class SigningKeyRepository {

    private final DSLContext dsl;

    public Optional<String> findFirst() {
        return dsl.select(SIGNING_KEY.PRIVATE_KEY)
                .from(SIGNING_KEY)
                .orderBy(SIGNING_KEY.CREATED_AT, SIGNING_KEY.ID)
                .limit(1)
                .fetchOptional(SIGNING_KEY.PRIVATE_KEY);
    }

    public void save(String keyId, String encryptedKey) {
        dsl.insertInto(SIGNING_KEY)
                .set(SIGNING_KEY.ID, keyId)
                .set(SIGNING_KEY.PRIVATE_KEY, encryptedKey)
                .execute();
    }
}
