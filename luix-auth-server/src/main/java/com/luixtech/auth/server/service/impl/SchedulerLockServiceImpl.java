package com.luixtech.auth.server.service.impl;

import com.luixtech.auth.server.repository.SchedulerLockRepository;
import com.luixtech.auth.server.service.SchedulerLockService;
import lombok.AllArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.Instant;

@Service
@AllArgsConstructor
public class SchedulerLockServiceImpl implements SchedulerLockService {
    private final SchedulerLockRepository schedulerLockRepository;

    @Override
    public boolean isLockHeld(String id, String lockedBy) {
        return schedulerLockRepository.countByIdAndLockedByAndLockUntilAfter(id, lockedBy, Instant.now()) > 0;
    }
}
