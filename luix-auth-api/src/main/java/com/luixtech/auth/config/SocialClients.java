package com.luixtech.auth.config;

import com.luixtech.auth.enums.SocialProvider;
import com.luixtech.auth.util.AuthPaths;
import org.springframework.security.config.oauth2.client.CommonOAuth2Provider;
import org.springframework.security.oauth2.client.registration.ClientRegistration;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;

import java.util.ArrayList;
import java.util.List;

/** Google and GitHub, as far as their client IDs are configured. */
@Component
public class SocialClients {

    private final List<ClientRegistration> registrations = new ArrayList<>();

    public SocialClients(ApplicationProperties applicationProperties) {
        String callback = applicationProperties.getUrl().getAppUrl() + AuthPaths.SOCIAL_CALLBACK + "/";
        ApplicationProperties.Social social = applicationProperties.getSocial();
        add(CommonOAuth2Provider.GOOGLE, SocialProvider.GOOGLE, social.getGoogle(), callback, "openid", "profile", "email");
        add(CommonOAuth2Provider.GITHUB, SocialProvider.GITHUB, social.getGithub(), callback, "read:user", "user:email");
    }

    public List<ClientRegistration> getRegistrations() {
        return registrations;
    }

    public List<String> getProviders() {
        return registrations.stream().map(registration -> registration.getRegistrationId()).toList();
    }

    private void add(CommonOAuth2Provider template, SocialProvider provider, ApplicationProperties.SocialClient client,
                     String callback, String... scopes) {
        if (!StringUtils.hasText(client.getClientId()) || !StringUtils.hasText(client.getClientSecret())) {
            return;
        }
        registrations.add(template.getBuilder(provider.getId())
                .clientId(client.getClientId())
                .clientSecret(client.getClientSecret())
                .redirectUri(callback + provider.getId())
                .scope(scopes)
                .build());
    }
}
