package com.luixtech.auth.server.service;

import com.luixtech.auth.server.domain.DataDict;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

import java.util.List;

public interface DataDictService {
    void initAllTimezones();

    Page<DataDict> find(Pageable pageable, String id, String categoryCode, Boolean enabled);

    void batchUpdateCategoryCode(List<String> ids, String targetCategoryCode);

    List<DataDict> findAllTimezone();

    void updateTimezoneUtcOffset();
}
