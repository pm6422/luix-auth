package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.UserAvatar;
import org.springframework.data.jpa.repository.JpaRepository;

public interface UserAvatarRepository extends JpaRepository<UserAvatar, String> {

}
