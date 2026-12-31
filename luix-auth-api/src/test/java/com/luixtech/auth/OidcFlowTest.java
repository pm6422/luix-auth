package com.luixtech.auth;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.ApplicationRequestDTO;
import com.luixtech.auth.dto.ApplicationSecretDTO;
import com.luixtech.auth.dto.UserRequestDTO;
import com.luixtech.auth.enums.ApplicationType;
import com.nimbusds.jose.crypto.ECDSAVerifier;
import com.nimbusds.jose.jwk.JWKSet;
import com.nimbusds.jwt.SignedJWT;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Base64;
import java.util.LinkedHashMap;
import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;

/** What other applications do. */
class OidcFlowTest extends ServerTest {

    private static final String SCOPE = "openid profile email roles offline_access";
    private static final String VERIFIER = "a-verifier-that-is-long-enough-for-the-rules-0123456789";

    @Test
    void describesItself() {
        JsonNode provider = json(newBrowser().get("/.well-known/openid-configuration"));

        assertThat(provider.get("issuer").asString()).isEqualTo(APP_URL);
        assertThat(provider.get("authorization_endpoint").asString()).isEqualTo(APP_URL + "/oidc/auth");
        assertThat(provider.get("token_endpoint").asString()).isEqualTo(APP_URL + "/oidc/token");
        assertThat(provider.get("jwks_uri").asString()).isEqualTo(APP_URL + "/oidc/jwks");
        assertThat(provider.get("userinfo_endpoint").asString()).isEqualTo(APP_URL + "/oidc/me");
        assertThat(provider.get("end_session_endpoint").asString()).isEqualTo(APP_URL + "/oidc/session/end");
        assertThat(provider.get("id_token_signing_alg_values_supported").values())
                .extracting(value -> value.asString()).containsExactly("ES384");
        assertThat(provider.get("scopes_supported").values())
                .extracting(value -> value.asString()).containsExactlyInAnyOrder(SCOPE.split(" "));
    }

    @Test
    void neverPublishesThePrivateKey() {
        assertThat(newBrowser().get("/oidc/jwks").body()).contains("\"kid\"").doesNotContain("\"d\"");
    }

    @Test
    void signsInWithCodeAndRefreshesTokens() throws Exception {
        AppUser user = createUser(AppUser.ROLE_ADMIN);
        ApplicationSecretDTO app = createApplication(ApplicationType.WEB);
        Browser browser = newBrowser();
        String request = authorize(app, Map.of());

        // Guests see the sign-in page, which leads back to the request
        String signInPage = location(browser.get(request));
        assertThat(signInPage).startsWith(APP_URL + "/sign-in?continue=");
        String continueUrl = queryOf(signInPage).get("continue");
        assertThat(continueUrl).startsWith("/oidc/auth?");
        assertThat(queryOf(continueUrl)).isEqualTo(queryOf(request));
        assertThat(browser.login(user.getUsername(), PASSWORD).statusCode()).isEqualTo(204);

        String callback = location(browser.get(continueUrl));
        assertThat(callback).startsWith(REDIRECT_URI + "?");
        assertThat(queryOf(callback)).containsEntry("state", "state 1");
        JsonNode tokens = json(exchange(app, queryOf(callback).get("code")));

        String idToken = tokens.get("id_token").asString();
        SignedJWT signed = SignedJWT.parse(idToken);
        JWKSet keys = JWKSet.parse(newBrowser().get("/oidc/jwks").body());
        assertThat(signed.verify(new ECDSAVerifier(
                keys.getKeyByKeyId(signed.getHeader().getKeyID()).toECKey()))).isTrue();
        JsonNode idClaims = claims(idToken);
        assertThat(header(idToken).get("alg").asString()).isEqualTo("ES384");
        assertThat(idClaims.get("iss").asString()).isEqualTo(APP_URL);
        assertThat(idClaims.get("sub").asString()).isEqualTo(user.getId());
        assertThat(idClaims.get("nonce").asString()).isEqualTo("nonce-1");
        assertThat(idClaims.get("email").asString()).isEqualTo(user.getEmail());
        assertThat(idClaims.get("email_verified").asBoolean()).isTrue();
        assertThat(idClaims.get("roles").get(0).asString()).isEqualTo("admin");
        assertThat(idClaims.has("sid")).isFalse();

        String accessToken = tokens.get("access_token").asString();
        assertThat(header(accessToken).get("typ").asString()).isEqualTo("at+jwt");
        assertThat(header(accessToken).get("alg").asString()).isEqualTo("ES384");
        assertThat(claims(accessToken).get("aud").toString()).contains(API);
        assertThat(claims(accessToken).get("roles").get(0).asString()).isEqualTo("admin");

        JsonNode userInfo = json(newBrowser().get("/oidc/me", "Authorization", "Bearer " + accessToken));
        assertThat(userInfo.get("sub").asString()).isEqualTo(user.getId());
        assertThat(userInfo.get("name").asString()).isEqualTo("Test User");
        assertThat(userInfo.get("roles").get(0).asString()).isEqualTo("admin");

        // The new tokens have the current role, and each refresh token works once
        String refreshToken = tokens.get("refresh_token").asString();
        JsonNode refreshed = json(refresh(app, refreshToken));
        assertThat(claims(refreshed.get("access_token").asString()).get("sub").asString()).isEqualTo(user.getId());
        assertThat(refreshed.get("refresh_token").asString()).isNotEqualTo(refreshToken);
        assertThat(refresh(app, refreshToken).statusCode()).isEqualTo(400);

        // Disabling the user ends everything
        UserRequestDTO disabled = new UserRequestDTO();
        disabled.setEnabled(false);
        userService.update(user.getId(), disabled, "someone-else");
        assertThat(refresh(app, refreshed.get("refresh_token").asString()).statusCode()).isEqualTo(400);
        assertThat(browser.get("/api/users/me").statusCode()).isEqualTo(401);
    }

    @Test
    void answersPromptNoneWithoutAPage() {
        ApplicationSecretDTO app = createApplication(ApplicationType.WEB);
        Browser browser = newBrowser();
        String request = authorize(app, Map.of("prompt", "none"));

        assertThat(location(browser.get(request))).startsWith(REDIRECT_URI + "?");
        assertThat(queryOf(location(browser.get(request))))
                .containsEntry("error", "login_required").containsEntry("state", "state 1");

        browser.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);
        assertThat(queryOf(location(browser.get(request)))).containsKey("code");
    }

    @Test
    void asksAgainWhenTheApplicationWantsIt() {
        ApplicationSecretDTO app = createApplication(ApplicationType.WEB);
        Browser browser = newBrowser();
        browser.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);

        String signInPage = location(browser.get(authorize(app, Map.of("prompt", "login"))));

        assertThat(signInPage).startsWith(APP_URL + "/sign-in?continue=");
        assertThat(queryOf(queryOf(signInPage).get("continue"))).doesNotContainKey("prompt");
        // Another account signs in, and the application gets that one
        AppUser other = createUser(AppUser.ROLE_USER);
        browser.login(other.getUsername(), PASSWORD);
        String code = queryOf(location(browser.get(queryOf(signInPage).get("continue")))).get("code");
        assertThat(claims(json(exchange(app, code)).get("id_token").asString()).get("sub").asString())
                .isEqualTo(other.getId());
    }

    @Test
    void neverRedirectsToUnknownAddresses() {
        ApplicationSecretDTO app = createApplication(ApplicationType.WEB);
        Browser browser = newBrowser();
        browser.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);

        assertThat(location(browser.get(authorize(app, Map.of("redirect_uri", "https://evil.test/")))))
                .isEqualTo(APP_URL + "/request-error");
        assertThat(location(browser.get(authorize(app, Map.of("client_id", "unknown")))))
                .isEqualTo(APP_URL + "/request-error");
        assertThat(location(browser.get(authorize(app, Map.of("redirect_uri", "http://localhost:3057/callback")))))
                .startsWith("http://localhost:3057/callback?code=");
        assertThat(queryOf(location(browser.get(authorize(app, Map.of("scope", "openid unknown"))))))
                .containsEntry("error", "invalid_scope");
    }

    @Test
    void needsPkceInTheBrowser() throws Exception {
        ApplicationSecretDTO app = createApplication(ApplicationType.SPA);
        assertThat(app.getClientSecret()).isNull();
        Browser browser = newBrowser();
        browser.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);

        assertThat(queryOf(location(browser.get(authorize(app, Map.of())))))
                .containsEntry("error", "invalid_request");

        String challenge = Base64.getUrlEncoder().withoutPadding().encodeToString(
                MessageDigest.getInstance("SHA-256").digest(VERIFIER.getBytes(StandardCharsets.US_ASCII)));
        String code = queryOf(location(browser.get(authorize(app, Map.of(
                "code_challenge", challenge, "code_challenge_method", "S256"))))).get("code");
        HttpResponse<String> response = newBrowser().postForm("/oidc/token", Map.of(
                "grant_type", "authorization_code", "code", code, "redirect_uri", REDIRECT_URI,
                "client_id", app.getClientId(), "code_verifier", VERIFIER), "Origin", "https://app.test");
        assertThat(response.headers().firstValue("Access-Control-Allow-Origin")).contains("https://app.test");
        JsonNode tokens = json(response);
        assertThat(tokens.get("id_token").asString()).isNotBlank();
        assertThat(tokens.has("refresh_token")).isFalse();

        assertThat(newBrowser().get("/oidc/me", "Origin", "https://evil.test").headers()
                .firstValue("Access-Control-Allow-Origin")).isEmpty();
    }

    @Test
    void givesTokensToMachines() {
        ApplicationSecretDTO app = createApplication(ApplicationType.M2M);

        String accessToken = json(newBrowser().postForm("/oidc/token",
                Map.of("grant_type", "client_credentials"), "Authorization", basic(app))).get("access_token").asString();

        assertThat(header(accessToken).get("typ").asString()).isEqualTo("at+jwt");
        assertThat(claims(accessToken).get("sub").asString()).isEqualTo(app.getClientId());
        assertThat(claims(accessToken).get("aud").toString()).contains(API);
        assertThat(claims(accessToken).has("roles")).isFalse();
        // Such a token is not a user
        assertThat(newBrowser().get("/oidc/me", "Authorization", "Bearer " + accessToken).statusCode()).isNotEqualTo(200);
        assertThat(newBrowser().get("/api/users", "Authorization", "Bearer " + accessToken).statusCode()).isEqualTo(401);
    }

    @Test
    void rejectsDisabledApplicationsAndOldSecrets() {
        ApplicationSecretDTO app = createApplication(ApplicationType.M2M);
        String id = applicationService.findEnabledByClientId(app.getClientId()).orElseThrow().getId();
        ApplicationSecretDTO renewed = applicationService.rotateSecret(id);
        Map<String, String> form = Map.of("grant_type", "client_credentials");

        assertThat(newBrowser().postForm("/oidc/token", form, "Authorization", basic(app)).statusCode()).isEqualTo(401);
        assertThat(newBrowser().postForm("/oidc/token", form, "Authorization", basic(renewed)).statusCode()).isEqualTo(200);

        ApplicationRequestDTO disabled = new ApplicationRequestDTO();
        disabled.setName("Test App");
        disabled.setEnabled(false);
        applicationService.update(id, disabled);
        assertThat(newBrowser().postForm("/oidc/token", form, "Authorization", basic(renewed)).statusCode()).isEqualTo(401);
    }

    @Test
    void signsOutAndReturnsToTheApplication() {
        ApplicationSecretDTO app = createApplication(ApplicationType.WEB);
        AppUser user = createUser(AppUser.ROLE_USER);
        Browser browser = newBrowser();
        browser.login(user.getUsername(), PASSWORD);
        String idToken = json(exchange(app, queryOf(location(browser.get(authorize(app, Map.of())))).get("code")))
                .get("id_token").asString();
        // A new session of the same user can be ended with the old token
        browser.login(user.getUsername(), PASSWORD);

        String signOut = "/oidc/session/end?" + encode(Map.of(
                "id_token_hint", idToken, "post_logout_redirect_uri", AFTER_SIGN_OUT));
        assertThat(location(browser.get(signOut))).isEqualTo(AFTER_SIGN_OUT);
        assertThat(browser.get("/api/users/me").statusCode()).isEqualTo(401);

        // Once more, without a session, and with an unknown address
        assertThat(location(browser.get(signOut))).isEqualTo(AFTER_SIGN_OUT);
        assertThat(location(browser.get("/oidc/session/end?" + encode(Map.of(
                "id_token_hint", idToken, "post_logout_redirect_uri", "https://evil.test/")))))
                .isEqualTo(APP_URL + "/");
    }

    private static String authorize(ApplicationSecretDTO app, Map<String, String> changes) {
        Map<String, String> parameters = new LinkedHashMap<>(Map.of(
                "response_type", "code",
                "client_id", app.getClientId(),
                "redirect_uri", REDIRECT_URI,
                "scope", SCOPE,
                "state", "state 1",
                "nonce", "nonce-1"));
        parameters.putAll(changes);
        return "/oidc/auth?" + encode(parameters);
    }

    private HttpResponse<String> exchange(ApplicationSecretDTO app, String code) {
        return newBrowser().postForm("/oidc/token", Map.of(
                "grant_type", "authorization_code", "code", code, "redirect_uri", REDIRECT_URI),
                "Authorization", basic(app));
    }

    private HttpResponse<String> refresh(ApplicationSecretDTO app, String refreshToken) {
        return newBrowser().postForm("/oidc/token", Map.of(
                "grant_type", "refresh_token", "refresh_token", refreshToken), "Authorization", basic(app));
    }

    private static String basic(ApplicationSecretDTO app) {
        return "Basic " + Base64.getEncoder().encodeToString(
                (app.getClientId() + ":" + app.getClientSecret()).getBytes(StandardCharsets.UTF_8));
    }
}
