package com.luixtech.auth.util;

import org.springframework.util.StringUtils;
import org.springframework.web.util.UriUtils;

import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.StringJoiner;

public final class AuthPaths {

    public static final String AUTHORIZE = "/oidc/auth";
    public static final String TOKEN = "/oidc/token";
    public static final String JWKS = "/oidc/jwks";
    public static final String USER_INFO = "/oidc/me";
    public static final String END_SESSION = "/oidc/session/end";
    public static final String REVOKE = "/oidc/token/revocation";
    public static final String INTROSPECT = "/oidc/token/introspection";

    public static final String SOCIAL_LOGIN = "/api/auth/social";
    public static final String SOCIAL_CALLBACK = "/callback";
    public static final String LOGOUT = "/api/auth/logout";

    /** Pages of the frontend. */
    public static final String SIGN_IN_PAGE = "/sign-in";
    public static final String REQUEST_ERROR_PAGE = "/request-error";

    /** The authorization request to go on with after signing in. */
    public static final String CONTINUE = "continue";
    public static final String PROMPT = "prompt";

    private AuthPaths() {
    }

    /** The authorization request without the prompt, which has been fulfilled when the browser returns to it. */
    public static String authorizationRequest(Map<String, String[]> parameters) {
        StringJoiner query = new StringJoiner("&");
        parameters.forEach((name, values) -> {
            if (!PROMPT.equals(name)) {
                for (String value : values) {
                    query.add(encode(name) + "=" + encode(value));
                }
            }
        });
        return AUTHORIZE + "?" + query;
    }

    public static String signInPage(String error, String continueUrl) {
        StringJoiner query = new StringJoiner("&", "?", "").setEmptyValue("");
        if (error != null) {
            query.add("error=" + encode(error));
        }
        if (isAuthorizationRequest(continueUrl)) {
            query.add(CONTINUE + "=" + encode(continueUrl));
        }
        return SIGN_IN_PAGE + query;
    }

    /** Only these may be continued, so that a link cannot lead to another site. */
    public static boolean isAuthorizationRequest(String url) {
        return StringUtils.hasText(url) && url.startsWith(AUTHORIZE + "?");
    }

    private static String encode(String value) {
        return UriUtils.encode(value, StandardCharsets.UTF_8);
    }
}
