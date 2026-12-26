package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.Notification;
import org.springframework.data.jpa.repository.JpaRepository;

public interface NotificationRepository extends JpaRepository<Notification, String> {
}
