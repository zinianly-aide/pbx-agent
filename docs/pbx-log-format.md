# PBX log format

Records are separated by `~~~` and may span spaces/newlines. Fields are separated by `*`:

1. CallType (`OG` or `IC`)
2. Seq
3. Caller
4. CallerStatus
5. Callee
6. Duration
7. StartDate
8. StartTime
9. EndDate
10. EndTime
11. AccountCode
12. Reserved
13. ResultCode

`EventTime` is parsed from StartDate + StartTime. `event_id` is `MD5(seq + caller + callee + start_time)`.
