package com.luixtech.auth;

import com.luixtech.auth.config.ApplicationProperties;
import com.luixtech.auth.config.SocialClients;
import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.UserRequestDTO;
import com.sun.net.httpserver.HttpServer;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.TestConfiguration;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Import;
import org.springframework.context.annotation.Primary;
import org.springframework.security.oauth2.client.registration.ClientRegistration;
import org.springframework.test.context.TestPropertySource;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.function.Supplier;

import static org.assertj.core.api.Assertions.assertThat;

/** Signs in with a local copy of GitHub. */
@TestPropertySource(properties = {
        "GOOGLE_CLIENT_ID=google-id", "GOOGLE_CLIENT_SECRET=google-secret",
        "GITHUB_CLIENT_ID=github-id", "GITHUB_CLIENT_SECRET=github-secret"})
@Import(SocialLoginTest.LocalGithub.class)
class SocialLoginTest extends ServerTest {

    private static HttpServer github;
    private static String user;
    private static String emails;

    @BeforeAll
    static void startGithub() throws IOException {
        github = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        serve("/token", () -> "{\"access_token\":\"t\",\"token_type\":\"bearer\",\"scope\":\"user:email\"}");
        serve("/user", () -> user);
        serve("/user/emails", () -> emails);
        github.start();
    }

    @AfterAll
    static void stopGithub() {
        github.stop(0);
    }

    @BeforeEach
    void useNewAccount() {
        user = "{\"id\":%d,\"login\":\"octo\",\"email\":\"public@example.com\",\"avatar_url\":\"https://github.test/a.png\"}"
                .formatted(UUID.randomUUID().getMostSignificantBits() >>> 1);
    }

    @Test
    void offersTheConfiguredProviders() {
        Browser browser = newBrowser();
        assertThat(json(browser.get("/api/auth/config")).get("socialProviders").toString())
                .isEqualTo("[\"google\",\"github\"]");

        String google = location(browser.get("/api/auth/social/google"));
        assertThat(google).startsWith("https://accounts.google.com/");
        assertThat(queryOf(google))
                .containsEntry("redirect_uri", APP_URL + "/callback/google")
                .containsEntry("prompt", "select_account");
    }

    @Test
    void connectsTheUserWithTheSameVerifiedAddress() {
        AppUser existing = createUser(AppUser.ROLE_USER);
        emails = "[{\"email\":\"other@example.com\",\"primary\":false,\"verified\":true},"
                + "{\"email\":\"%s\",\"primary\":true,\"verified\":true}]".formatted(existing.getEmail());
        Browser browser = newBrowser();

        String continueUrl = "/oidc/auth?client_id=x&state=a%20b";
        assertThat(signIn(browser, continueUrl)).isEqualTo(APP_URL + continueUrl);
        assertThat(json(browser.get("/api/users/me")).get("id").asString()).isEqualTo(existing.getId());
        assertThat(json(browser.get("/api/users/me")).get("picture").asString()).isEqualTo("https://github.test/a.png");

        // From now on the address at GitHub does not matter
        emails = "[]";
        Browser later = newBrowser();
        assertThat(signIn(later, "https://evil.test/")).isEqualTo(APP_URL + "/");
        assertThat(json(later.get("/api/users/me")).get("id").asString()).isEqualTo(existing.getId());

        UserRequestDTO disabled = new UserRequestDTO();
        disabled.setEnabled(false);
        userService.update(existing.getId(), disabled, "someone-else");
        Browser refused = newBrowser();
        assertThat(signIn(refused, null)).isEqualTo(APP_URL + "/sign-in?error=account_disabled");
        assertThat(refused.get("/api/users/me").statusCode()).isEqualTo(401);
    }

    @Test
    void refusesUnknownAndUnverifiedAddresses() {
        AppUser existing = createUser(AppUser.ROLE_USER);
        emails = "[{\"email\":\"%s\",\"primary\":true,\"verified\":false}]".formatted(existing.getEmail());
        Browser browser = newBrowser();
        assertThat(signIn(browser, "/oidc/auth?client_id=x"))
                .isEqualTo(APP_URL + "/sign-in?error=access_denied&continue=%2Foidc%2Fauth%3Fclient_id%3Dx");
        assertThat(browser.get("/api/users/me").statusCode()).isEqualTo(401);

        emails = "[{\"email\":\"nobody@example.com\",\"primary\":true,\"verified\":true}]";
        assertThat(signIn(newBrowser(), null)).isEqualTo(APP_URL + "/sign-in?error=access_denied");
    }

    @Test
    void reportsACancelledSignIn() {
        Browser browser = newBrowser();
        String state = queryOf(location(browser.get("/api/auth/social/github"))).get("state");

        assertThat(location(browser.get("/callback/github?" + encode(Map.of("error", "access_denied", "state", state)))))
                .isEqualTo(APP_URL + "/sign-in?error=authentication_failed");
        assertThat(location(browser.get("/callback/github?code=c&state=forged")))
                .isEqualTo(APP_URL + "/sign-in?error=authentication_failed");
    }

    private static String signIn(Browser browser, String continueUrl) {
        String start = "/api/auth/social/github"
                + (continueUrl == null ? "" : "?" + encode(Map.of("continue", continueUrl)));
        String state = queryOf(location(browser.get(start))).get("state");
        return location(browser.get("/callback/github?" + encode(Map.of("code", "c", "state", state))));
    }

    private static void serve(String path, Supplier<String> body) {
        github.createContext(path, exchange -> {
            byte[] bytes = body.get().getBytes(StandardCharsets.UTF_8);
            exchange.getResponseHeaders().add("Content-Type", "application/json");
            exchange.sendResponseHeaders(200, bytes.length);
            exchange.getResponseBody().write(bytes);
            exchange.close();
        });
    }

    @TestConfiguration
    static class LocalGithub {

        @Bean
        @Primary
        SocialClients localSocialClients(ApplicationProperties applicationProperties) {
            return new SocialClients(applicationProperties) {
                @Override
                public List<ClientRegistration> getRegistrations() {
                    String url = "http://127.0.0.1:" + github.getAddress().getPort();
                    return super.getRegistrations().stream()
                            .map(registration -> "github".equals(registration.getRegistrationId())
                                    ? ClientRegistration.withClientRegistration(registration)
                                            .tokenUri(url + "/token")
                                            .userInfoUri(url + "/user")
                                            .build()
                                    : registration)
                            .toList();
                }
            };
        }
    }
}
