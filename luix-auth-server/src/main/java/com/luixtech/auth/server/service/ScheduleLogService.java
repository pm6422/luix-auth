package com.luixtech.auth.server.service;

import com.luixtech.auth.server.domain.ScheduleLog;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

public interface ScheduleLogService {
    Page<ScheduleLog> find(Pageable pageable, String scheduleName, String status);
}
