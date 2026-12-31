package com.luixtech.auth;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.ApplicationRequestDTO;
import com.luixtech.auth.dto.ApplicationSecretDTO;
import com.luixtech.auth.dto.UserRequestDTO;
import com.luixtech.auth.enums.ApplicationType;
import com.luixtech.auth.service.ApplicationService;
import com.luixtech.auth.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.web.util.UriComponentsBuilder;
import org.testcontainers.postgresql.PostgreSQLContainer;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.CookieManager;
import java.net.HttpCookie;
import java.net.URI;
import java.net.URLDecoder;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.util.Base64;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.stream.Collectors;

/** Runs the whole server with a database. The tests share both, so each one creates its own users. */
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT, properties = {
        "spring.profiles.active=test",
        "APP_URL=" + ServerTest.APP_URL,
        "APP_SECRET_KEY=MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=",
        "INIT_ADMIN_USERNAME=admin",
        "INIT_ADMIN_PASSWORD=" + ServerTest.PASSWORD
})
public abstract class ServerTest {

    protected static final String APP_URL = "http://auth.test";
    protected static final String PASSWORD = "correct horse battery";
    protected static final String REDIRECT_URI = "https://app.test/callback";
    protected static final String AFTER_SIGN_OUT = "https://app.test/";
    protected static final String API = "https://api.test";

    private static final PostgreSQLContainer POSTGRES = new PostgreSQLContainer("postgres:18-alpine");

    @Autowired
    protected UserService userService;
    @Autowired
    protected ApplicationService applicationService;
    @Autowired
    protected ObjectMapper objectMapper;
    @LocalServerPort
    private int port;

    @DynamicPropertySource
    static void useDatabase(DynamicPropertyRegistry registry) {
        POSTGRES.start();
        registry.add("spring.datasource.url", () -> POSTGRES.getJdbcUrl() + "&stringtype=unspecified");
        registry.add("spring.datasource.username", POSTGRES::getUsername);
        registry.add("spring.datasource.password", POSTGRES::getPassword);
    }

    protected AppUser createUser(String role) {
        String username = "user-" + UUID.randomUUID().toString().substring(0, 8);
        UserRequestDTO request = new UserRequestDTO();
        request.setUsername(username);
        request.setEmail(username + "@example.com");
        request.setName("Test User");
        request.setPassword(PASSWORD);
        request.setRole(role);
        return userService.create(request);
    }

    protected ApplicationSecretDTO createApplication(ApplicationType type) {
        ApplicationRequestDTO request = new ApplicationRequestDTO();
        request.setName("Test App");
        request.setType(type);
        request.setRedirectUris(List.of(REDIRECT_URI, "http://localhost:3057/callback"));
        request.setPostLogoutRedirectUris(List.of(AFTER_SIGN_OUT));
        request.setApiResources(List.of(API));
        return applicationService.create(request);
    }

    protected Browser newBrowser() {
        return new Browser();
    }

    protected static Map<String, String> queryOf(String url) {
        Map<String, String> query = new LinkedHashMap<>();
        UriComponentsBuilder.fromUriString(url).build().getQueryParams().forEach((name, values) ->
                query.put(name, URLDecoder.decode(values.getFirst(), StandardCharsets.UTF_8)));
        return query;
    }

    protected static String location(HttpResponse<String> response) {
        return response.headers().firstValue("Location").orElse(null);
    }

    protected JsonNode json(HttpResponse<String> response) {
        return objectMapper.readTree(response.body());
    }

    protected JsonNode claims(String jwt) {
        return part(jwt, 1);
    }

    protected JsonNode header(String jwt) {
        return part(jwt, 0);
    }

    private JsonNode part(String jwt, int index) {
        return objectMapper.readTree(Base64.getUrlDecoder().decode(jwt.split("\\.")[index]));
    }

    /** Keeps cookies and does not follow redirects. */
    protected class Browser {

        private final CookieManager cookies = new CookieManager();
        private final HttpClient client = HttpClient.newBuilder().cookieHandler(cookies).build();

        public HttpResponse<String> get(String url, String... headers) {
            return send(request(url).GET(), headers);
        }

        public HttpResponse<String> postForm(String url, Map<String, String> form, String... headers) {
            return send(request(url)
                    .header("Content-Type", "application/x-www-form-urlencoded")
                    .POST(HttpRequest.BodyPublishers.ofString(encode(form))), headers);
        }

        /** Sends the CSRF token like the frontend. */
        public HttpResponse<String> sendJson(String method, String url, Object body) {
            if (csrfToken() == null) {
                get("/api/auth/config");
            }
            return sendJson(method, url, body, csrfToken());
        }

        public HttpResponse<String> sendJson(String method, String url, Object body, String csrfToken) {
            HttpRequest.Builder request = request(url)
                    .header("Content-Type", "application/json")
                    .method(method, HttpRequest.BodyPublishers.ofString(objectMapper.writeValueAsString(body)));
            return csrfToken == null ? send(request) : send(request, "X-XSRF-TOKEN", csrfToken);
        }

        public HttpResponse<String> login(String username, String password) {
            return sendJson("POST", "/api/auth/login", Map.of("username", username, "password", password));
        }

        public String csrfToken() {
            return cookie("XSRF-TOKEN");
        }

        public String cookie(String name) {
            return cookies.getCookieStore().getCookies().stream()
                    .filter(cookie -> name.equals(cookie.getName()))
                    .map(HttpCookie::getValue)
                    .findFirst()
                    .orElse(null);
        }

        private HttpRequest.Builder request(String url) {
            String path = url.startsWith(APP_URL) ? url.substring(APP_URL.length()) : url;
            return HttpRequest.newBuilder(URI.create("http://localhost:" + port + path));
        }

        private HttpResponse<String> send(HttpRequest.Builder request, String... headers) {
            try {
                if (headers.length > 0) {
                    request.headers(headers);
                }
                return client.send(request.build(), HttpResponse.BodyHandlers.ofString());
            } catch (IOException e) {
                throw new UncheckedIOException(e);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new IllegalStateException(e);
            }
        }
    }

    protected static String encode(Map<String, String> parameters) {
        return parameters.entrySet().stream()
                .map(entry -> entry.getKey() + "=" + URLEncoder.encode(entry.getValue(), StandardCharsets.UTF_8))
                .collect(Collectors.joining("&"));
    }
}
