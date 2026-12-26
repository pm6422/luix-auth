package com.luixtech.auth.server.statemachine;

public enum UserState {
    CREATED,
    INACTIVATED,
    ACTIVATED,
    DISABLED,
    ENABLED,
    SIGNED_IN,
    SIGNED_OUT
}