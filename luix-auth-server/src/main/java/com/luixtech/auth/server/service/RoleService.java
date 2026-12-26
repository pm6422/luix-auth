package com.luixtech.auth.server.service;

import com.luixtech.auth.server.domain.Role;
import com.luixtech.auth.server.dto.ManagedRole;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

import java.util.Set;

public interface RoleService {
    Page<Role> find(Pageable pageable, String id);

    Set<String> findAllIds();

    Role insert(ManagedRole managedRole);

    Role update(ManagedRole managedRole);
}
