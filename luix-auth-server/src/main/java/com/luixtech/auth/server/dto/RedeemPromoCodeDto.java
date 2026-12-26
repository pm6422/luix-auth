package com.luixtech.auth.server.dto;

import jakarta.validation.constraints.NotEmpty;
import lombok.Data;

@Data
public class RedeemPromoCodeDto {
    @NotEmpty
    private String code;
}
