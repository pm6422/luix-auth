package com.luixtech.auth.server.config;

import com.luixtech.auth.server.AuthServerApplication;
import org.springframework.context.annotation.Configuration;
import org.springframework.data.jpa.repository.config.EnableJpaRepositories;
import org.springframework.transaction.annotation.EnableTransactionManagement;

@Configuration
@EnableJpaRepositories(basePackageClasses = AuthServerApplication.class)
@EnableTransactionManagement
public class DatabaseConfiguration {
}
