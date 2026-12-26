package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.Role;
import org.springframework.data.jpa.repository.JpaRepository;

public interface RoleRepository extends JpaRepository<Role, String> {

}
