package com.luixtech.auth.server.service;

public interface SchedulerLockService {

    boolean isLockHeld(String id, String lockedBy);
}
