package com.luixtech.auth;

import com.luixtech.auth.domain.AppUser;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

import java.net.http.HttpResponse;
import java.util.List;
import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;

/** What the sign-in page and the console do. */
class ConsoleApiTest extends ServerTest {

    @Test
    void createsTheFirstAdministrator() {
        Browser browser = newBrowser();
        assertThat(browser.login(" Admin ", PASSWORD).statusCode()).isEqualTo(204);

        JsonNode user = json(browser.get("/api/users/me"));
        assertThat(user.get("username").asString()).isEqualTo("admin");
        assertThat(user.get("isAdmin").asBoolean()).isTrue();
        assertThat(user.has("admin")).isFalse();
        assertThat(user.get("timeFormatId").asString()).isEqualTo("24H");
    }

    @Test
    void separatesGuestsUsersAndAdministrators() {
        Browser guest = newBrowser();
        assertThat(guest.get("/api/auth/config").statusCode()).isEqualTo(200);
        assertThat(guest.get("/management/health").statusCode()).isEqualTo(200);
        assertThat(guest.get("/management/health/liveness").statusCode()).isEqualTo(200);
        assertThat(guest.get("/api/users/me").statusCode()).isEqualTo(401);
        assertThat(guest.get("/api/users").statusCode()).isEqualTo(401);
        assertThat(guest.get("/management/metrics").statusCode()).isEqualTo(401);

        Browser user = newBrowser();
        user.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);
        assertThat(user.get("/api/users/me").statusCode()).isEqualTo(200);
        assertThat(user.get("/api/time-zones").statusCode()).isEqualTo(200);
        assertThat(user.get("/api/users").statusCode()).isEqualTo(403);
        assertThat(user.get("/api/applications").statusCode()).isEqualTo(403);
        assertThat(user.get("/management/metrics").statusCode()).isEqualTo(403);

        Browser admin = admin();
        assertThat(admin.get("/api/users").statusCode()).isEqualTo(200);
        assertThat(admin.get("/api/applications").statusCode()).isEqualTo(200);
        assertThat(admin.get("/management/metrics").statusCode()).isEqualTo(200);
    }

    @Test
    void needsTheCsrfToken() {
        Browser browser = newBrowser();
        Map<String, String> login = Map.of("username", "admin", "password", PASSWORD);
        assertThat(browser.sendJson("POST", "/api/auth/login", login, null).statusCode()).isEqualTo(403);
        assertThat(browser.sendJson("POST", "/api/auth/login", login).statusCode()).isEqualTo(204);
        assertThat(browser.sendJson("PATCH", "/api/users/me", Map.of("timeFormatId", "12H"), "wrong").statusCode())
                .isEqualTo(403);
        assertThat(browser.sendJson("PATCH", "/api/users/me", Map.of("timeFormatId", "24H")).statusCode())
                .isEqualTo(200);
    }

    @Test
    void signsOutWithAPlainForm() {
        Browser browser = newBrowser();
        browser.login(createUser(AppUser.ROLE_USER).getUsername(), PASSWORD);

        assertThat(location(browser.postForm("/api/auth/logout", Map.of()))).isEqualTo(APP_URL + "/");
        assertThat(browser.get("/api/users/me").statusCode()).isEqualTo(401);
    }

    @Test
    void changesTheSessionWhenSigningIn() {
        AppUser user = createUser(AppUser.ROLE_USER);
        Browser browser = newBrowser();
        browser.login(user.getUsername(), PASSWORD);
        String first = browser.cookie("LUIX_AUTH_SESSION");
        browser.login(user.getEmail().toUpperCase(), PASSWORD);

        assertThat(browser.cookie("LUIX_AUTH_SESSION")).isNotBlank().isNotEqualTo(first);
        assertThat(newBrowser().get("/api/users/me", "Cookie", "LUIX_AUTH_SESSION=" + first).statusCode())
                .isEqualTo(401);
    }

    @Test
    void locksAfterTooManyAttempts() {
        AppUser user = createUser(AppUser.ROLE_USER);
        String unknown = "nobody-" + user.getUsername();
        for (int attempt = 0; attempt < 5; attempt++) {
            // The email address and the username count together
            String login = attempt % 2 == 0 ? user.getUsername() : user.getEmail();
            HttpResponse<String> response = newBrowser().login(login, "wrong password");
            assertThat(response.statusCode()).isEqualTo(401);
            assertThat(newBrowser().login(unknown, "wrong password").body()).isEqualTo(response.body());
        }

        assertThat(newBrowser().login(user.getUsername(), PASSWORD).statusCode()).isEqualTo(429);
        assertThat(newBrowser().login(unknown, PASSWORD).statusCode()).isEqualTo(429);
    }

    @Test
    void changesThePasswordAndSignsOutOtherBrowsers() {
        AppUser user = createUser(AppUser.ROLE_USER);
        Browser current = newBrowser();
        Browser other = newBrowser();
        current.login(user.getUsername(), PASSWORD);
        other.login(user.getUsername(), PASSWORD);

        assertThat(changePassword(current, "wrong password", "a new password").statusCode()).isEqualTo(400);
        assertThat(changePassword(current, PASSWORD, "short").statusCode()).isEqualTo(400);
        assertThat(changePassword(current, PASSWORD, "a new password").statusCode()).isEqualTo(204);

        assertThat(current.get("/api/users/me").statusCode()).isEqualTo(200);
        assertThat(other.get("/api/users/me").statusCode()).isEqualTo(401);
        assertThat(newBrowser().login(user.getUsername(), PASSWORD).statusCode()).isEqualTo(401);
        assertThat(newBrowser().login(user.getUsername(), "a new password").statusCode()).isEqualTo(204);
    }

    @Test
    void managesUsers() {
        Browser admin = admin();
        JsonNode created = json(admin.sendJson("POST", "/api/users", Map.of(
                "username", "Managed", "email", "Managed@Example.com", "password", PASSWORD, "role", "ROLE_USER")));
        String id = created.get("id").asString();
        assertThat(created.get("username").asString()).isEqualTo("managed");
        assertThat(created.has("passwordHash")).isFalse();
        assertThat(admin.sendJson("POST", "/api/users", Map.of("username", "managed")).statusCode()).isEqualTo(409);
        assertThat(admin.sendJson("POST", "/api/users", Map.of("username", "no spaces")).statusCode()).isEqualTo(400);

        Browser user = newBrowser();
        user.login("managed@example.com", PASSWORD);
        assertThat(admin.sendJson("PUT", "/api/users/batch/status", Map.of("ids", List.of(id), "enabled", false))
                .statusCode()).isEqualTo(200);
        assertThat(user.get("/api/users/me").statusCode()).isEqualTo(401);
        assertThat(user.login("managed", PASSWORD).statusCode()).isEqualTo(403);

        assertThat(admin.sendJson("DELETE", "/api/users/" + id, Map.of()).statusCode()).isEqualTo(204);
        assertThat(user.login("managed", PASSWORD).statusCode()).isEqualTo(401);
    }

    @Test
    void protectsAdministratorsFromThemselves() {
        Browser admin = admin();
        String id = json(admin.get("/api/users/me")).get("id").asString();

        assertThat(admin.sendJson("DELETE", "/api/users/" + id, Map.of()).statusCode()).isBetween(400, 409);
        assertThat(admin.sendJson("PUT", "/api/users/" + id, Map.of("enabled", false)).statusCode()).isBetween(400, 409);
        assertThat(admin.sendJson("PUT", "/api/users/" + id, Map.of("role", "ROLE_USER")).statusCode())
                .isBetween(400, 409);
        assertThat(admin.get("/api/users").statusCode()).isEqualTo(200);
    }

    @Test
    void managesApplications() {
        Browser admin = admin();
        assertThat(admin.sendJson("POST", "/api/applications", Map.of(
                "name", "App", "type", "WEB", "redirectUris", List.of("http://app.test/callback"))).statusCode())
                .isEqualTo(400);
        JsonNode created = json(admin.sendJson("POST", "/api/applications", Map.of(
                "name", "App", "type", "WEB", "redirectUris", List.of("https://app.test/callback"))));
        String clientId = created.get("clientId").asString();
        assertThat(created.get("clientSecret").asString()).isNotBlank();
        assertThat(json(newBrowser().get("/api/auth/application?clientId=" + clientId)).get("name").asString())
                .isEqualTo("App");
        assertThat(newBrowser().get("/api/auth/application?clientId=unknown").statusCode()).isEqualTo(404);

        String list = admin.get("/api/applications").body();
        assertThat(list).contains(clientId).doesNotContain("ecret");
    }

    private Browser admin() {
        Browser browser = newBrowser();
        browser.login("admin", PASSWORD);
        return browser;
    }

    private static HttpResponse<String> changePassword(Browser browser, String current, String next) {
        return browser.sendJson("PUT", "/api/users/me/password",
                Map.of("currentPassword", current, "newPassword", next));
    }
}
