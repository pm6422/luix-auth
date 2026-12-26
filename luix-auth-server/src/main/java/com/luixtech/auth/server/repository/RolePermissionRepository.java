package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.RolePermission;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.List;
import java.util.Set;

public interface RolePermissionRepository extends JpaRepository<RolePermission, String> {

    List<RolePermission> findByRoleId(String roleId);

    List<RolePermission> findByRoleIdIn(Set<String> roleIds);

    void deleteByRoleIdAndPermissionIdIn(String roleId, Set<String> permissionsToDelete);

}
