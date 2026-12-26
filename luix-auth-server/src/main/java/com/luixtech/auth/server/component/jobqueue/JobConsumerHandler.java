package com.luixtech.auth.server.component.jobqueue;

import com.luixtech.auth.server.domain.JobQueue;

public interface JobConsumerHandler {
    String getChannel();

    void handle(JobQueue job) throws Exception;
}