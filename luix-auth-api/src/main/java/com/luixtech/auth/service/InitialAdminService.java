package com.luixtech.auth.service;

import com.luixtech.auth.config.ApplicationProperties;
import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.UserRequestDTO;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.boot.ApplicationArguments;
import org.springframework.boot.ApplicationRunner;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;

/** Creates the first administrator. Does nothing once there is one, also when the variables change. */
@Service
@RequiredArgsConstructor
@Slf4j
public class InitialAdminService implements ApplicationRunner {

    private final ApplicationProperties applicationProperties;
    private final UserService userService;

    @Override
    public void run(ApplicationArguments args) {
        if (userService.getAll().stream().anyMatch(user -> AppUser.ROLE_ADMIN.equals(user.getRole()))) {
            return;
        }
        ApplicationProperties.InitAdmin initAdmin = applicationProperties.getInitAdmin();
        if (!StringUtils.hasText(initAdmin.getUsername()) || !StringUtils.hasText(initAdmin.getPassword())) {
            log.warn("There is no administrator: set INIT_ADMIN_USERNAME and INIT_ADMIN_PASSWORD and restart.");
            return;
        }
        UserRequestDTO request = new UserRequestDTO();
        request.setUsername(initAdmin.getUsername());
        request.setPassword(initAdmin.getPassword());
        request.setRole(AppUser.ROLE_ADMIN);
        userService.create(request);
        log.info("Created the first administrator.");
    }
}
