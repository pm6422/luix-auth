package com.luixtech.auth.service;

import com.luixtech.auth.repository.SigningKeyRepository;
import com.luixtech.core.crypto.AesGcmCrypto;
import com.luixtech.core.crypto.CryptoException;
import com.luixtech.core.id.TsidGenerator;
import com.nimbusds.jose.JOSEException;
import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.jwk.Curve;
import com.nimbusds.jose.jwk.ECKey;
import com.nimbusds.jose.jwk.KeyUse;
import com.nimbusds.jose.jwk.gen.ECKeyGenerator;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;

import java.text.ParseException;
import java.util.Optional;

/** The key that signs all tokens. It is created at the first start and stored encrypted. */
@Service
@RequiredArgsConstructor
@Slf4j
public class SigningKeyService {

    private final SigningKeyRepository signingKeyRepository;
    private final AesGcmCrypto aesGcmCrypto;

    public ECKey getOrCreate() {
        Optional<String> stored = signingKeyRepository.findFirst();
        if (stored.isPresent()) {
            return decrypt(stored.get());
        }
        try {
            ECKey key = new ECKeyGenerator(Curve.P_384)
                    .keyID(TsidGenerator.ensureId(null))
                    .keyUse(KeyUse.SIGNATURE)
                    .algorithm(JWSAlgorithm.ES384)
                    .generate();
            signingKeyRepository.save(key.getKeyID(), aesGcmCrypto.encrypt(key.toJSONString()));
            log.info("Created signing key {}.", key.getKeyID());
            return key;
        } catch (JOSEException e) {
            throw new IllegalStateException("Could not create the signing key", e);
        }
    }

    private ECKey decrypt(String encryptedKey) {
        try {
            return ECKey.parse(aesGcmCrypto.decrypt(encryptedKey));
        } catch (CryptoException | ParseException e) {
            throw new IllegalStateException(
                    "Could not decrypt the signing key: APP_SECRET_KEY must be the one from the first start", e);
        }
    }
}
