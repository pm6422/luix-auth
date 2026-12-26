package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.SecurityAuditLog;
import org.springframework.data.jpa.repository.JpaRepository;

public interface SecurityAuditLogRepository extends JpaRepository<SecurityAuditLog, String> {
}
