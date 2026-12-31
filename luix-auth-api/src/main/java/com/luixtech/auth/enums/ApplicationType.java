package com.luixtech.auth.enums;

public enum ApplicationType {
    /** Has a server that keeps the client secret. */
    WEB,
    /** Runs in the browser only, so it has no secret and must use PKCE. */
    SPA,
    /** Machine to machine: gets tokens for itself, nobody signs in. */
    M2M
}
