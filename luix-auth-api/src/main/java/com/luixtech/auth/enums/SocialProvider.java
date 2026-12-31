package com.luixtech.auth.enums;

import java.util.Locale;

public enum SocialProvider {
    GOOGLE,
    GITHUB;

    /** The name in addresses and in the database. */
    public String getId() {
        return name().toLowerCase(Locale.ROOT);
    }

    public static SocialProvider of(String id) {
        return valueOf(id.toUpperCase(Locale.ROOT));
    }
}
