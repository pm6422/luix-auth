package com.luixtech.auth.server.repository;

import com.luixtech.auth.server.domain.DataDict;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.util.List;

public interface DataDictRepository extends JpaRepository<DataDict, String> {

    DataDict findFirstByOrderByIdAsc();

    List<DataDict> findByCategoryCode(String timezone);

    List<DataDict> findByCategoryCodeAndEnabledIsTrue(String timezone);

    boolean existsByCategoryCodeAndDictCode(String categoryCode, String dictCode);

    @Modifying
    @Query("UPDATE DataDict d SET d.categoryCode = :categoryCode WHERE d.id IN :ids")
    void updateCategoryCodeByIdIn(@Param("ids") List<String> ids, @Param("categoryCode") String categoryCode);
}
