package com.luixtech.auth.resourceserver;

import com.luixtech.springbootframework.EnableLuixSpringBootFramework;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;


@SpringBootApplication
@EnableLuixSpringBootFramework
public class AuthResourceServerApplication {

    public static void main(String[] args) {
        SpringApplication.run(AuthResourceServerApplication.class, args);
    }

}
