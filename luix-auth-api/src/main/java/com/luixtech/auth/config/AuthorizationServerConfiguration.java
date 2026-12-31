package com.luixtech.auth.config;

import com.luixtech.auth.repository.AppUserRepository;
import com.luixtech.auth.service.ApplicationService;
import com.luixtech.auth.service.SigningKeyService;
import com.luixtech.auth.service.UserClaimsService;
import com.luixtech.auth.util.AuthPaths;
import com.luixtech.boot.oidc.PassportOidcSupport;
import com.nimbusds.jose.jwk.JWKSet;
import com.nimbusds.jose.jwk.source.ImmutableJWKSet;
import com.nimbusds.jose.jwk.source.JWKSource;
import com.nimbusds.jose.proc.SecurityContext;
import jakarta.servlet.http.HttpServletRequest;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatus;
import org.springframework.jdbc.core.JdbcOperations;
import org.springframework.security.config.Customizer;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configurers.HeadersConfigurer;
import org.springframework.security.config.annotation.web.configurers.oauth2.server.authorization.OAuth2AuthorizationServerConfigurer;
import org.springframework.security.core.session.SessionInformation;
import org.springframework.security.core.session.SessionRegistry;
import org.springframework.security.oauth2.core.DelegatingOAuth2TokenValidator;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2ErrorCodes;
import org.springframework.security.oauth2.core.oidc.OidcUserInfo;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtIssuerValidator;
import org.springframework.security.oauth2.jwt.JwtTimestampValidator;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.oauth2.server.authorization.JdbcOAuth2AuthorizationService;
import org.springframework.security.oauth2.server.authorization.OAuth2AuthorizationService;
import org.springframework.security.oauth2.server.authorization.client.RegisteredClientRepository;
import org.springframework.security.oauth2.server.authorization.oidc.OidcProviderConfiguration;
import org.springframework.security.oauth2.server.authorization.oidc.authentication.OidcUserInfoAuthenticationContext;
import org.springframework.security.oauth2.server.authorization.settings.AuthorizationServerSettings;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.authentication.HttpStatusEntryPoint;
import org.springframework.security.web.csrf.CsrfFilter;
import org.springframework.security.web.header.writers.ReferrerPolicyHeaderWriter.ReferrerPolicy;
import org.springframework.security.web.savedrequest.NullRequestCache;
import org.springframework.security.web.servlet.util.matcher.PathPatternRequestMatcher;
import org.springframework.web.cors.CorsConfiguration;
import org.springframework.web.cors.CorsConfigurationSource;

import java.time.Duration;
import java.util.List;

/** The OpenID Connect endpoints that other applications use. */
@Configuration
@RequiredArgsConstructor
@Slf4j
public class AuthorizationServerConfiguration {

    private final ApplicationProperties applicationProperties;
    private final ApplicationService applicationService;
    private final AppUserRepository appUserRepository;
    private final UserClaimsService userClaimsService;

    @Bean
    @Order(1)
    public SecurityFilterChain authorizationServerFilterChain(HttpSecurity http) throws Exception {
        String appUrl = applicationProperties.getUrl().getAppUrl();
        OAuth2AuthorizationServerConfigurer authorizationServer = new OAuth2AuthorizationServerConfigurer();
        http
                .securityMatcher(authorizationServer.getEndpointsMatcher())
                .with(authorizationServer, server -> server
                        .authorizationEndpoint(endpoint -> endpoint
                                .errorResponseHandler(new AuthorizationErrorHandler(appUrl)))
                        .oidc(oidc -> oidc
                                .providerConfigurationEndpoint(endpoint -> endpoint
                                        .providerConfigurationCustomizer(this::describeProvider))
                                .userInfoEndpoint(endpoint -> endpoint
                                        .userInfoMapper(this::getUserInfo))
                                // Nothing to end any more, or another user is signed in by now
                                .logoutEndpoint(endpoint -> endpoint
                                        .errorResponseHandler((request, response, e) -> {
                                            log.warn("Rejected a sign-out request: {}", e.getMessage());
                                            response.sendRedirect(appUrl + "/");
                                        }))))
                .authorizeHttpRequests(auth -> auth
                        // Without a session it answers login_required instead of showing the sign-in page
                        .requestMatchers(AuthorizationServerConfiguration::isSilentRequest).permitAll()
                        .anyRequest().authenticated())
                // Access tokens of the user info endpoint
                .oauth2ResourceServer(oauth2 -> oauth2.jwt(Customizer.withDefaults()))
                .cors(cors -> cors.configurationSource(corsConfigurationSource()))
                .headers(AuthorizationServerConfiguration::configureHeaders)
                .requestCache(cache -> cache.requestCache(new NullRequestCache()))
                .addFilterBefore(new LoginPromptFilter(appUrl), CsrfFilter.class)
                .exceptionHandling(exceptions -> exceptions
                        .defaultAuthenticationEntryPointFor(
                                (request, response, e) -> response.sendRedirect(appUrl + AuthPaths.signInPage(
                                        null, AuthPaths.authorizationRequest(request.getParameterMap()))),
                                PathPatternRequestMatcher.withDefaults().matcher(AuthPaths.AUTHORIZE))
                        .defaultAuthenticationEntryPointFor(
                                new HttpStatusEntryPoint(HttpStatus.UNAUTHORIZED), request -> true));
        return http.build();
    }

    private static boolean isSilentRequest(HttpServletRequest request) {
        return AuthPaths.AUTHORIZE.equals(request.getRequestURI())
                && "none".equals(request.getParameter(AuthPaths.PROMPT));
    }

    static void configureHeaders(HeadersConfigurer<HttpSecurity> headers) {
        headers
                .contentSecurityPolicy(policy -> policy.policyDirectives("frame-ancestors 'none'"))
                .referrerPolicy(policy -> policy.policy(ReferrerPolicy.STRICT_ORIGIN_WHEN_CROSS_ORIGIN));
    }

    @Bean
    public AuthorizationServerSettings authorizationServerSettings() {
        return AuthorizationServerSettings.builder()
                .issuer(applicationProperties.getUrl().getAppUrl())
                .authorizationEndpoint(AuthPaths.AUTHORIZE)
                .tokenEndpoint(AuthPaths.TOKEN)
                .jwkSetEndpoint(AuthPaths.JWKS)
                .oidcUserInfoEndpoint(AuthPaths.USER_INFO)
                .oidcLogoutEndpoint(AuthPaths.END_SESSION)
                .tokenRevocationEndpoint(AuthPaths.REVOKE)
                .tokenIntrospectionEndpoint(AuthPaths.INTROSPECT)
                .build();
    }

    @Bean
    public OAuth2AuthorizationService authorizationService(
            JdbcOperations jdbcOperations, RegisteredClientRepository registeredClientRepository) {
        return new JdbcOAuth2AuthorizationService(jdbcOperations, registeredClientRepository);
    }

    @Bean
    public JWKSource<SecurityContext> jwkSource(SigningKeyService signingKeyService) {
        return new ImmutableJWKSet<>(new JWKSet(signingKeyService.getOrCreate()));
    }

    @Bean
    public JwtDecoder jwtDecoder(JWKSource<SecurityContext> jwkSource) {
        NimbusJwtDecoder decoder = NimbusJwtDecoder.withJwkSource(jwkSource)
                .jwsAlgorithm(SignatureAlgorithm.ES384)
                .build();
        decoder.setJwtValidator(new DelegatingOAuth2TokenValidator<>(
                PassportOidcSupport.jwtTypeValidator(),
                new JwtTimestampValidator(),
                new JwtIssuerValidator(applicationProperties.getUrl().getAppUrl())));
        return decoder;
    }

    /**
     * Sessions are not tracked. Otherwise the tokens would name the session, and signing out of an application would
     * fail after the user signed in again.
     */
    @Bean
    public SessionRegistry sessionRegistry() {
        return new UntrackedSessionRegistry();
    }

    private void describeProvider(OidcProviderConfiguration.Builder provider) {
        provider
                .idTokenSigningAlgorithms(algorithms -> {
                    algorithms.clear();
                    algorithms.add(SignatureAlgorithm.ES384.getName());
                })
                .scopes(scopes -> {
                    scopes.clear();
                    scopes.addAll(UserClaimsService.SCOPES);
                });
    }

    private OidcUserInfo getUserInfo(OidcUserInfoAuthenticationContext context) {
        String userId = context.getAuthorization().getPrincipalName();
        OidcUserInfo.Builder userInfo = OidcUserInfo.builder().subject(userId);
        return appUserRepository.findById(userId)
                .map(user -> userInfo.claims(claims -> claims.putAll(
                        userClaimsService.getClaims(user, context.getAccessToken().getScopes()))).build())
                .orElseThrow(() -> new OAuth2AuthenticationException(OAuth2ErrorCodes.INVALID_TOKEN));
    }

    private CorsConfigurationSource corsConfigurationSource() {
        return request -> {
            String origin = request.getHeader(HttpHeaders.ORIGIN);
            if (origin == null || !applicationService.getSpaOrigins().contains(origin)) {
                return null;
            }
            CorsConfiguration configuration = new CorsConfiguration();
            configuration.setAllowedOrigins(List.of(origin));
            configuration.setAllowedMethods(List.of(HttpMethod.GET.name(), HttpMethod.POST.name()));
            configuration.setAllowedHeaders(List.of(HttpHeaders.AUTHORIZATION, HttpHeaders.CONTENT_TYPE));
            configuration.setMaxAge(Duration.ofHours(1));
            return configuration;
        };
    }

    private static class UntrackedSessionRegistry implements SessionRegistry {

        @Override
        public List<Object> getAllPrincipals() {
            return List.of();
        }

        @Override
        public List<SessionInformation> getAllSessions(Object principal, boolean includeExpiredSessions) {
            return List.of();
        }

        @Override
        public SessionInformation getSessionInformation(String sessionId) {
            return null;
        }

        @Override
        public void refreshLastRequest(String sessionId) {
            // Not tracked
        }

        @Override
        public void registerNewSession(String sessionId, Object principal) {
            // Not tracked
        }

        @Override
        public void removeSessionInformation(String sessionId) {
            // Not tracked
        }
    }
}
