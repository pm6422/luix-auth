package com.luixtech.auth.config;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.enums.SocialProvider;
import com.luixtech.auth.exception.LoginException;
import com.luixtech.auth.service.LoginService;
import com.luixtech.auth.service.LoginSessionService;
import com.luixtech.auth.util.AuthPaths;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import jakarta.servlet.http.HttpSession;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.core.Authentication;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClient;
import org.springframework.security.oauth2.client.authentication.OAuth2AuthenticationToken;
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository;
import org.springframework.security.oauth2.client.userinfo.DefaultOAuth2UserService;
import org.springframework.security.oauth2.client.userinfo.OAuth2UserRequest;
import org.springframework.security.oauth2.client.web.AuthorizationRequestRepository;
import org.springframework.security.oauth2.client.web.DefaultOAuth2AuthorizationRequestResolver;
import org.springframework.security.oauth2.client.web.HttpSessionOAuth2AuthorizationRequestRepository;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizedClientRepository;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.core.endpoint.OAuth2AuthorizationRequest;
import org.springframework.security.oauth2.core.oidc.StandardClaimNames;
import org.springframework.security.oauth2.core.user.DefaultOAuth2User;
import org.springframework.security.oauth2.core.user.OAuth2User;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;

import java.io.IOException;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/** Adds the sign-in with Google and GitHub to the security filters. */
@Component
@RequiredArgsConstructor
@Slf4j
public class SocialLoginConfigurer {

    private static final String CONTINUE_ATTRIBUTE = SocialLoginConfigurer.class.getName() + ".continue";

    private final SocialClients socialClients;
    private final LoginService loginService;
    private final LoginSessionService loginSessionService;
    private final ApplicationProperties applicationProperties;
    private final RestClient.Builder restClientBuilder;

    public void apply(HttpSecurity http) {
        if (socialClients.getRegistrations().isEmpty()) {
            return;
        }
        InMemoryClientRegistrationRepository registrations =
                new InMemoryClientRegistrationRepository(socialClients.getRegistrations());
        DefaultOAuth2AuthorizationRequestResolver resolver =
                new DefaultOAuth2AuthorizationRequestResolver(registrations, AuthPaths.SOCIAL_LOGIN);
        // Otherwise the provider picks the same account again after it was refused
        resolver.setAuthorizationRequestCustomizer(request -> request.additionalParameters(
                parameters -> parameters.put(AuthPaths.PROMPT, "select_account")));
        RestClient restClient = restClientBuilder.build();

        http.oauth2Login(login -> login
                .loginPage(AuthPaths.SIGN_IN_PAGE)
                .clientRegistrationRepository(registrations)
                .authorizedClientRepository(new DiscardingAuthorizedClientRepository())
                .authorizationEndpoint(endpoint -> endpoint
                        .authorizationRequestResolver(resolver)
                        .authorizationRequestRepository(new ContinuingRequestRepository()))
                .redirectionEndpoint(endpoint -> endpoint.baseUri(AuthPaths.SOCIAL_CALLBACK + "/*"))
                .userInfoEndpoint(endpoint -> endpoint.userService(request -> loadGithubUser(request, restClient)))
                .successHandler(this::onSuccess)
                .failureHandler(this::onFailure));
    }

    private void onSuccess(HttpServletRequest request, HttpServletResponse response, Authentication authentication)
            throws IOException {
        OAuth2AuthenticationToken token = (OAuth2AuthenticationToken) authentication;
        OAuth2User account = token.getPrincipal();
        String continueUrl = takeContinueUrl(request);
        try {
            AppUser user = loginService.loginWithSocialAccount(
                    SocialProvider.of(token.getAuthorizedClientRegistrationId()),
                    account.getName(),
                    Boolean.TRUE.equals(account.getAttribute(StandardClaimNames.EMAIL_VERIFIED))
                            ? account.getAttribute(StandardClaimNames.EMAIL) : null,
                    account.getAttribute(StandardClaimNames.PICTURE));
            loginSessionService.start(user, request, response);
            response.sendRedirect(applicationProperties.getUrl().getAppUrl()
                    + (AuthPaths.isAuthorizationRequest(continueUrl) ? continueUrl : "/"));
        } catch (LoginException e) {
            // Spring Security has stored the account of the provider as the signed-in user already
            SecurityContextHolder.clearContext();
            request.getSession().invalidate();
            redirectToSignIn(response, e.getReason().name().toLowerCase(Locale.ROOT), continueUrl);
        }
    }

    private void onFailure(HttpServletRequest request, HttpServletResponse response, AuthenticationException exception)
            throws IOException {
        log.warn("Social sign-in failed: {}", exception.getMessage());
        redirectToSignIn(response, "authentication_failed", takeContinueUrl(request));
    }

    private void redirectToSignIn(HttpServletResponse response, String error, String continueUrl) throws IOException {
        response.sendRedirect(applicationProperties.getUrl().getAppUrl() + AuthPaths.signInPage(error, continueUrl));
    }

    private static String takeContinueUrl(HttpServletRequest request) {
        HttpSession session = request.getSession(false);
        if (session == null) {
            return null;
        }
        String continueUrl = (String) session.getAttribute(CONTINUE_ATTRIBUTE);
        session.removeAttribute(CONTINUE_ATTRIBUTE);
        return continueUrl;
    }

    /** GitHub has another address for the email addresses, and only there it says whether they are verified. */
    private static OAuth2User loadGithubUser(OAuth2UserRequest request, RestClient restClient) {
        OAuth2User user = new DefaultOAuth2UserService().loadUser(request);
        String nameAttribute = request.getClientRegistration().getProviderDetails()
                .getUserInfoEndpoint().getUserNameAttributeName();
        Map<String, Object> attributes = new HashMap<>(user.getAttributes());
        attributes.remove(StandardClaimNames.EMAIL);
        attributes.put(StandardClaimNames.PICTURE, user.getAttribute("avatar_url"));
        try {
            List<Map<String, Object>> emails = restClient.get()
                    .uri(request.getClientRegistration().getProviderDetails().getUserInfoEndpoint().getUri() + "/emails")
                    .headers(headers -> headers.setBearerAuth(request.getAccessToken().getTokenValue()))
                    .retrieve()
                    .body(new ParameterizedTypeReference<>() {
                    });
            if (emails != null) {
                emails.stream()
                        .filter(email -> Boolean.TRUE.equals(email.get("primary"))
                                && Boolean.TRUE.equals(email.get("verified")))
                        .findFirst()
                        .ifPresent(email -> {
                            attributes.put(StandardClaimNames.EMAIL, email.get("email"));
                            attributes.put(StandardClaimNames.EMAIL_VERIFIED, true);
                        });
            }
        } catch (RestClientException e) {
            throw new OAuth2AuthenticationException(
                    new OAuth2Error("email_lookup_failed", "Could not read the email addresses", null), e);
        }
        return new DefaultOAuth2User(user.getAuthorities(), attributes, nameAttribute);
    }

    /** Remembers which application the user comes from. */
    private static class ContinuingRequestRepository
            implements AuthorizationRequestRepository<OAuth2AuthorizationRequest> {

        private final HttpSessionOAuth2AuthorizationRequestRepository delegate =
                new HttpSessionOAuth2AuthorizationRequestRepository();

        @Override
        public OAuth2AuthorizationRequest loadAuthorizationRequest(HttpServletRequest request) {
            return delegate.loadAuthorizationRequest(request);
        }

        @Override
        public void saveAuthorizationRequest(OAuth2AuthorizationRequest authorizationRequest,
                                             HttpServletRequest request, HttpServletResponse response) {
            delegate.saveAuthorizationRequest(authorizationRequest, request, response);
            request.getSession().setAttribute(CONTINUE_ATTRIBUTE, request.getParameter(AuthPaths.CONTINUE));
        }

        @Override
        public OAuth2AuthorizationRequest removeAuthorizationRequest(HttpServletRequest request,
                                                                     HttpServletResponse response) {
            return delegate.removeAuthorizationRequest(request, response);
        }
    }

    /** The tokens of the provider are not needed after signing in. */
    private static class DiscardingAuthorizedClientRepository implements OAuth2AuthorizedClientRepository {

        @Override
        public <T extends OAuth2AuthorizedClient> T loadAuthorizedClient(
                String clientRegistrationId, Authentication principal, HttpServletRequest request) {
            return null;
        }

        @Override
        public void saveAuthorizedClient(OAuth2AuthorizedClient authorizedClient, Authentication principal,
                                         HttpServletRequest request, HttpServletResponse response) {
            // Discarded
        }

        @Override
        public void removeAuthorizedClient(String clientRegistrationId, Authentication principal,
                                           HttpServletRequest request, HttpServletResponse response) {
            // Never stored
        }
    }
}
