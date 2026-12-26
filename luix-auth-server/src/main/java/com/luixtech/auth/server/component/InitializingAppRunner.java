package com.luixtech.auth.server.component;

import com.luixtech.auth.server.service.DataDictService;
import lombok.AllArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.boot.ApplicationArguments;
import org.springframework.boot.ApplicationRunner;
import org.springframework.stereotype.Component;


@Component
@AllArgsConstructor
@Slf4j
public class InitializingAppRunner implements ApplicationRunner {
    private final DataDictService dataDictService;

    @Override
    public void run(ApplicationArguments args) {
        dataDictService.initAllTimezones();
    }
}
