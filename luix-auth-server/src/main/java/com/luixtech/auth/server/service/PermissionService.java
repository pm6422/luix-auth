package com.luixtech.auth.server.service;

import com.luixtech.auth.server.domain.Permission;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

public interface PermissionService {
    Page<Permission> find(Pageable pageable, String resourceType, String action);
}
