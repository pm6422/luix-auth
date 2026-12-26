package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.Permission;
import org.springframework.data.jpa.repository.JpaRepository;

public interface PermissionRepository extends JpaRepository<Permission, String> {

}
