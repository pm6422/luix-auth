package com.luixtech.auth.dto;

import lombok.Data;

import java.util.List;

@Data
public class BatchRequestDTO {
    private List<String> ids;
    /** Only for changing the status. */
    private Boolean enabled;
}
